package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/util/guid"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/config"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

// TestMain 为本包测试指定独立临时 SQLite 数据库并初始化表结构。
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "clavis-cmd-test-*")
	if err != nil {
		panic(err)
	}
	link := fmt.Sprintf("sqlite::@file(%s)", filepath.ToSlash(filepath.Join(dir, "cmd-test.db")))
	if adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile); ok {
		adapter.SetContent(fmt.Sprintf("database:\n  default:\n    link: %q\n", link))
	}
	if err := dbinit.Run(context.Background()); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type routerTestAPI struct{}

type protectedReq struct {
	g.Meta `path:"/probe/protected" method:"get"`
}

type protectedRes struct {
	OK bool `json:"ok"`
}

func (c *routerTestAPI) Protected(_ context.Context, _ *protectedReq) (*protectedRes, error) {
	return &protectedRes{OK: true}, nil
}

type panicReq struct {
	g.Meta `path:"/probe/panic" method:"get"`
}

func (c *routerTestAPI) Panic(_ context.Context, _ *panicReq) (*protectedRes, error) {
	panic("boom-secret")
}

type notFoundReq struct {
	g.Meta `path:"/probe/not-found" method:"get"`
}

func (c *routerTestAPI) NotFound(_ context.Context, _ *notFoundReq) (*protectedRes, error) {
	return nil, gerror.NewCode(gcode.CodeNotFound, "row secret")
}

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func testServerConfig() *config.Config {
	return &config.Config{
		JWT: config.JWT{
			Secret: "test-secret", AccessExpire: "15m", RefreshExpire: "1h",
			CookieName: "clavis_refresh_token", CookieSecure: false,
		},
		CORS: config.CORS{AllowOrigins: "https://app.example"},
	}
}

func startTestServer(t *testing.T, bind func(*ghttp.RouterGroup)) (baseURL string, tokens *jwt.Manager) {
	t.Helper()
	s := g.Server(guid.S())
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	s.SetAddr(addr)
	s.SetDumpRouterMap(false)
	s.SetOpenApiPath("/api.json")
	s.SetSwaggerPath("/swagger")
	cfg := testServerConfig()
	tokens, err = jwt.New(cfg.JWT.Secret, 15*time.Minute, time.Hour, jwt.NewMemoryBlacklist())
	if err != nil {
		t.Fatal(err)
	}
	registerRoutesWith(s, cfg, tokens, bind)
	s.Start()
	t.Cleanup(func() { s.Shutdown() })
	waitListening(t, addr)
	return "http://" + addr, tokens
}

func startProductionTestServer(t *testing.T) string {
	t.Helper()
	base, _ := startTestServer(t, nil)
	return base
}

func startRouterTestServer(t *testing.T) (baseURL, accessToken string) {
	t.Helper()
	base, tokens := startTestServer(t, func(group *ghttp.RouterGroup) {
		group.Bind(&routerTestAPI{})
	})
	var err error
	adminID, err := g.DB().Model("cl_user").Where("username", "admin").Value("id")
	if err != nil || adminID.Int64() == 0 {
		t.Fatalf("find seeded admin: %v", err)
	}
	accessToken, err = tokens.GenerateAccessToken(adminID.Int64(), "admin", []string{"super_admin"})
	if err != nil {
		t.Fatal(err)
	}
	return base, accessToken
}

func waitListening(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("server %s not listening", addr)
}

func doRouterRequest(t *testing.T, method, url, body string, header map[string]string) (int, http.Header, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, b
}

func decodeRouterResponse(t *testing.T, body []byte) apiResponse {
	t.Helper()
	var res apiResponse
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("decode response %q: %v", string(body), err)
	}
	return res
}

func TestRegisterRoutes(t *testing.T) {
	base, access := startRouterTestServer(t)
	origin := "https://app.example"

	t.Run("unknown route returns unified JSON with CORS and request id", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/unknown", "", map[string]string{"Origin": origin})
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40400 || res.Message != "资源不存在" {
			t.Fatalf("unexpected response: %+v", res)
		}
		if got := header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if header.Get("X-Request-Id") == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("wrong method returns unified JSON with CORS and request id", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/probe/protected", "", map[string]string{
			"Origin":        origin,
			"Authorization": "Bearer " + access,
		})
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40400 || res.Message != "资源不存在" {
			t.Fatalf("unexpected response: %+v", res)
		}
		if got := header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if header.Get("X-Request-Id") == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("preflight options for unknown route", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodOptions, base+"/api/v1/unknown", "", map[string]string{
			"Origin":                        origin,
			"Access-Control-Request-Method": http.MethodGet,
		})
		if status != http.StatusNoContent {
			t.Fatalf("status = %d, want 204, body = %s", status, body)
		}
		if got := header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
	})

	t.Run("missing token is wrapped by group auth middleware", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/probe/protected", "", map[string]string{"Origin": origin})
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40100 {
			t.Fatalf("unexpected response: %+v", res)
		}
		if got := header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if header.Get("X-Request-Id") == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("authenticated route succeeds through permission middleware", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/probe/protected", "", map[string]string{
			"Origin":        origin,
			"Authorization": "Bearer " + access,
		})
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 || string(res.Data) != `{"ok":true}` {
			t.Fatalf("unexpected response: %+v", res)
		}
		if header.Get("X-Request-Id") == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("public login route succeeds without token", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/login", "{\"username\":\"admin\",\"password\":\"123456\"}", map[string]string{
			"Content-Type": "application/json",
		})
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
		if header.Get("Set-Cookie") == "" {
			t.Fatal("login did not set refresh cookie")
		}
	})

	t.Run("wrong method on public login path matches no route", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/auth/login", "", nil)
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40400 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("public refresh route reaches handler without token", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40100 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("panic returns unified internal error", func(t *testing.T) {
		status, header, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/probe/panic", "", map[string]string{
			"Origin":        origin,
			"Authorization": "Bearer " + access,
		})
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 50000 || res.Message != "服务内部错误" {
			t.Fatalf("unexpected response: %+v", res)
		}
		if strings.Contains(string(body), "boom-secret") {
			t.Fatalf("panic leaked: %s", body)
		}
		if got := header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if header.Get("X-Request-Id") == "" {
			t.Fatal("X-Request-Id is empty")
		}
	})

	t.Run("not found error returns unified 404 without leaking details", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/probe/not-found", "", map[string]string{
			"Authorization": "Bearer " + access,
		})
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40400 || res.Message != "资源不存在" {
			t.Fatalf("unexpected response: %+v", res)
		}
		if strings.Contains(string(body), "row secret") {
			t.Fatalf("not found leaked details: %s", body)
		}
	})

	t.Run("openapi document is accessible and not wrapped", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api.json", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		var doc map[string]any
		if err := json.Unmarshal(body, &doc); err != nil {
			t.Fatalf("decode openapi %q: %v", string(body), err)
		}
		if _, ok := doc["openapi"]; !ok {
			t.Fatalf("openapi document missing openapi key: %s", body)
		}
		if _, ok := doc["code"]; ok {
			t.Fatalf("openapi document was wrapped: %s", body)
		}
	})

	t.Run("swagger ui is accessible and not wrapped", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/swagger", "", nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		lower := strings.ToLower(string(body))
		if strings.HasPrefix(strings.TrimSpace(string(body)), "{\"code\"") {
			t.Fatalf("swagger response was wrapped: %s", body)
		}
		if !strings.Contains(lower, "redoc") && !strings.Contains(lower, "swagger") {
			t.Fatalf("unexpected swagger response: %s", body)
		}
		if !strings.Contains(string(body), "/api.json") {
			t.Fatalf("swagger response does not reference openapi spec: %s", body)
		}
	})
}
