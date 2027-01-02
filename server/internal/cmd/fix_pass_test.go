package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"

	"github.com/chang110/clavis/internal/config"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

type failingSetBlacklist struct {
	inner jwt.Blacklist
	fail  atomic.Bool
}

func (b *failingSetBlacklist) Set(ctx context.Context, jti string, ttl time.Duration) error {
	if b.fail.Load() {
		return errors.New("blacklist backend unavailable: secret-internal")
	}
	return b.inner.Set(ctx, jti, ttl)
}

func (b *failingSetBlacklist) Has(ctx context.Context, jti string) (bool, error) {
	return b.inner.Has(ctx, jti)
}

func (b *failingSetBlacklist) Consume(ctx context.Context, jti string, ttl time.Duration) (bool, error) {
	return b.inner.Consume(ctx, jti, ttl)
}

func startFixPassServer(t *testing.T, cfg *config.Config, blacklist jwt.Blacklist, bind func(*ghttp.RouterGroup)) (string, *jwt.Manager) {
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
	tokens, err := jwt.New(cfg.JWT.Secret, 15*time.Minute, time.Hour, blacklist)
	if err != nil {
		t.Fatal(err)
	}
	registerRoutesWith(s, cfg, tokens, bind)
	s.Start()
	t.Cleanup(func() { s.Shutdown() })
	waitListening(t, addr)
	return "http://" + addr, tokens
}

func TestStartupSyncAfterRouteBind(t *testing.T) {
	if _, err := g.DB().Model("cl_role_api").Where("1=1").Delete(); err != nil {
		t.Fatalf("clear cl_role_api: %v", err)
	}
	if _, err := g.DB().Model("cl_api").Where("1=1").Delete(); err != nil {
		t.Fatalf("clear cl_api: %v", err)
	}
	if count, err := g.DB().Model("cl_api").Count(); err != nil || count != 0 {
		t.Fatalf("cl_api before startup = %d, err = %v", count, err)
	}

	cfg := testServerConfig()
	cfg.App.SyncApiOnStart = true
	base, _ := startFixPassServer(t, cfg, jwt.NewMemoryBlacklist(), nil)
	t.Cleanup(func() {
		_, _ = g.DB().Model("cl_role_api").Where("1=1").Delete()
		_, _ = g.DB().Model("cl_api").Where("1=1").Delete()
	})

	wantAPIs := len(currentBusinessRoutes())
	if count, err := g.DB().Model("cl_api").Count(); err != nil || count != wantAPIs {
		t.Fatalf("cl_api after startup = %d, err = %v, want %d", count, err, wantAPIs)
	}
	adminBindings := apiBindings(t, roleIDByCode(t, "admin"))
	if len(adminBindings) != wantAPIs {
		t.Fatalf("admin bindings after startup = %d, want %d", len(adminBindings), wantAPIs)
	}
	userBindings := apiBindings(t, roleIDByCode(t, "user"))
	if len(userBindings) != 8 {
		t.Fatalf("user bindings after startup = %d, want 8", len(userBindings))
	}

	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	username := fmt.Sprintf("fix_rbac_%d", time.Now().UnixNano()%1000000000)
	user := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{roleIDByCode(t, "user")})
	t.Cleanup(func() {
		doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, user.Id), nil, authHeader(adminAccess))
	})
	userAccess, _ := mustLogin(t, base, username, "secret123")
	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, authHeader(userAccess))
	if status != http.StatusForbidden || res.Code != 40300 {
		t.Fatalf("user role access to system users: status=%d res=%+v", status, res)
	}
}

type refreshConcurrentResult struct {
	status int
	body   []byte
	err    error
}

func TestAuthRefreshConcurrentReplay(t *testing.T) {
	base := startProductionTestServer(t)
	_, cookie := mustLogin(t, base, "admin", "123456")
	const workers = 30
	start := make(chan struct{})
	results := make(chan refreshConcurrentResult, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req, err := http.NewRequest(http.MethodPost, base+"/api/v1/auth/refresh", nil)
			if err != nil {
				results <- refreshConcurrentResult{err: err}
				return
			}
			req.Header.Set("Cookie", cookie.Name+"="+cookie.Value)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				results <- refreshConcurrentResult{err: err}
				return
			}
			body, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			results <- refreshConcurrentResult{status: resp.StatusCode, body: body, err: readErr}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	winners := 0
	rejected := 0
	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent refresh request error: %v", result.err)
		}
		switch result.status {
		case http.StatusOK:
			winners++
			body := strings.TrimSpace(string(result.body))
			if strings.HasPrefix(body, "{") || strings.Count(body, ".") != 2 {
				t.Fatalf("winning refresh body is not raw access token: %q", body)
			}
		case http.StatusUnauthorized:
			rejected++
			res := decodeRouterResponse(t, result.body)
			if res.Code != 40100 {
				t.Fatalf("rejected refresh response = %+v", res)
			}
		default:
			t.Fatalf("unexpected concurrent refresh status=%d body=%s", result.status, result.body)
		}
	}
	if winners != 1 || rejected != workers-1 {
		t.Fatalf("concurrent refresh winners=%d rejected=%d, want winners=1 rejected=%d", winners, rejected, workers-1)
	}
}

func TestAuthLogoutFailsWhenBlacklistWriteFails(t *testing.T) {
	blacklist := &failingSetBlacklist{inner: jwt.NewMemoryBlacklist()}
	base, _ := startFixPassServer(t, testServerConfig(), blacklist, nil)
	access, cookie := mustLogin(t, base, "admin", "123456")
	header := cookieHeader(cookie)
	header["Authorization"] = "Bearer " + access
	blacklist.fail.Store(true)

	status, respHeader, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/logout", "", header)
	if status != http.StatusInternalServerError {
		t.Fatalf("logout status = %d, body = %s", status, body)
	}
	res := decodeRouterResponse(t, body)
	if res.Code != 50000 {
		t.Fatalf("logout response = %+v", res)
	}
	hasChineseMessage(t, res.Message)
	if strings.Contains(string(body), "secret-internal") {
		t.Fatalf("logout leaks internal error: %s", body)
	}
	if findRefreshCookie(t, respHeader) != nil {
		t.Fatalf("failed logout must not clear refresh cookie: %v", respHeader.Values("Set-Cookie"))
	}
	if status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/user/info", "", authHeader(access)); status != http.StatusOK {
		t.Fatalf("access token should remain valid when revocation failed: status=%d body=%s", status, body)
	}

	blacklist.fail.Store(false)
	status, respHeader, body = doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/logout", "", header)
	if status != http.StatusOK {
		t.Fatalf("logout retry status = %d, body = %s", status, body)
	}
	if res := decodeRouterResponse(t, body); res.Code != 0 {
		t.Fatalf("logout retry response = %+v", res)
	}
	if findRefreshCookie(t, respHeader) == nil {
		t.Fatalf("successful logout did not clear cookie: %v", respHeader.Values("Set-Cookie"))
	}
}

func TestUserPasswordByteLength(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)
	tooLong := strings.Repeat("密", 25)
	if len([]byte(tooLong)) <= 72 {
		t.Fatalf("test password bytes = %d, want > 72", len([]byte(tooLong)))
	}

	username := fmt.Sprintf("fix_pwd_%d", time.Now().UnixNano()%1000000000)
	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
		"username": username,
		"password": tooLong,
		"nickname": "长密码用户",
		"roleIds":  []int64{roleIDByCode(t, "user")},
	}, adminHeader)
	if status != http.StatusBadRequest || res.Code != 40000 {
		t.Fatalf("create with multi-byte long password: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
	if count, err := g.DB().Model("cl_user").Where("username", username).Count(); err != nil || count != 0 {
		t.Fatalf("rejected user was created: count=%d err=%v", count, err)
	}

	maxBytes := strings.Repeat("密", 24)
	user := mustCreateUser(t, base, adminAccess, username, maxBytes, []int64{roleIDByCode(t, "user")})
	t.Cleanup(func() {
		doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, user.Id), nil, adminHeader)
	})
	if _, _, res := loginDecoded(t, base, username, maxBytes); res.Code != 0 {
		t.Fatalf("login with 72-byte password failed: %+v", res)
	}
	status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/password", base, user.Id), map[string]any{
		"password": tooLong,
	}, adminHeader)
	if status != http.StatusBadRequest || res.Code != 40000 {
		t.Fatalf("reset with multi-byte long password: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
}
