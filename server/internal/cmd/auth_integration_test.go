package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

const refreshCookieName = "clavis_refresh_token"

type loginData struct {
	AccessToken string `json:"accessToken"`
}

func doLogin(t *testing.T, base, username, password string) (int, http.Header, []byte) {
	t.Helper()
	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	return doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/login", body, map[string]string{
		"Content-Type": "application/json",
	})
}

func findRefreshCookie(t *testing.T, header http.Header) *http.Cookie {
	t.Helper()
	resp := &http.Response{Header: header}
	for _, cookie := range resp.Cookies() {
		if cookie.Name == refreshCookieName {
			return cookie
		}
	}
	return nil
}

func mustLogin(t *testing.T, base, username, password string) (string, *http.Cookie) {
	t.Helper()
	status, header, body := doLogin(t, base, username, password)
	if status != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", status, body)
	}
	res := decodeRouterResponse(t, body)
	if res.Code != 0 {
		t.Fatalf("login response = %+v", res)
	}
	var data loginData
	if err := json.Unmarshal(res.Data, &data); err != nil {
		t.Fatalf("decode login data %s: %v", res.Data, err)
	}
	if data.AccessToken == "" {
		t.Fatal("login returned empty accessToken")
	}
	cookie := findRefreshCookie(t, header)
	if cookie == nil || cookie.Value == "" {
		t.Fatalf("login missing refresh cookie: %v", header.Values("Set-Cookie"))
	}
	return data.AccessToken, cookie
}

func authHeader(access string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + access}
}

func cookieHeader(cookie *http.Cookie) map[string]string {
	return map[string]string{"Cookie": cookie.Name + "=" + cookie.Value}
}

func TestAuthLogin(t *testing.T) {
	base := startProductionTestServer(t)

	t.Run("admin login returns access token and refresh cookie", func(t *testing.T) {
		status, header, body := doLogin(t, base, "admin", "123456")
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
		var data loginData
		if err := json.Unmarshal(res.Data, &data); err != nil {
			t.Fatalf("decode login data: %v", err)
		}
		if data.AccessToken == "" {
			t.Fatal("accessToken is empty")
		}
		cookie := findRefreshCookie(t, header)
		if cookie == nil {
			t.Fatalf("missing refresh cookie: %v", header.Values("Set-Cookie"))
		}
		if cookie.Path != "/api/v1/auth" {
			t.Fatalf("cookie Path = %q", cookie.Path)
		}
		if !cookie.HttpOnly {
			t.Fatal("refresh cookie must be HttpOnly")
		}
		if cookie.SameSite != http.SameSiteLaxMode {
			t.Fatalf("cookie SameSite = %v", cookie.SameSite)
		}
		if cookie.Secure {
			t.Fatal("cookie Secure should be false in test config")
		}
		if cookie.MaxAge < 3590 || cookie.MaxAge > 3600 {
			t.Fatalf("cookie MaxAge = %d, want about 3600", cookie.MaxAge)
		}
	})

	t.Run("wrong password returns business error with Chinese message", func(t *testing.T) {
		status, _, body := doLogin(t, base, "admin", "wrong-password")
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 10000 {
			t.Fatalf("code = %d, want 10000", res.Code)
		}
		if !strings.Contains(res.Message, "用户名或密码错误") {
			t.Fatalf("message = %q", res.Message)
		}
	})

	t.Run("disabled user cannot login", func(t *testing.T) {
		hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
		if err != nil {
			t.Fatal(err)
		}
		username := fmt.Sprintf("disabled_t3_%d", time.Now().UnixNano())
		if _, err := g.DB().Model("cl_user").Data(g.Map{
			"username": username,
			"password": string(hash),
			"nickname": "禁用用户",
			"status":   0,
		}).Insert(); err != nil {
			t.Fatalf("insert disabled user: %v", err)
		}
		status, _, body := doLogin(t, base, username, "secret123")
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 10000 {
			t.Fatalf("code = %d, want 10000", res.Code)
		}
		if !strings.Contains(res.Message, "禁用") {
			t.Fatalf("message = %q", res.Message)
		}
	})
}

func TestAuthCurrentUserEndpoints(t *testing.T) {
	base := startProductionTestServer(t)
	access, _ := mustLogin(t, base, "admin", "123456")

	t.Run("codes returns all seeded permission codes", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/auth/codes", "", authHeader(access))
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
		var codes []string
		if err := json.Unmarshal(res.Data, &codes); err != nil {
			t.Fatalf("decode codes %s: %v", res.Data, err)
		}
		if codes == nil {
			t.Fatal("codes must be a JSON array, not null")
		}
		if len(codes) != 27 {
			t.Fatalf("codes length = %d, want 27: %v", len(codes), codes)
		}
		seen := map[string]bool{}
		for _, code := range codes {
			if seen[code] {
				t.Fatalf("duplicate code %q", code)
			}
			seen[code] = true
		}
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "permissions.md"))
		if err != nil {
			t.Fatal(err)
		}
		expected := map[string]bool{}
		for _, m := range regexp.MustCompile(`\x60([a-z]+:[a-z-]+:[a-z-]+)\x60`).FindAllStringSubmatch(string(raw), -1) {
			expected[m[1]] = true
		}
		if len(expected) != 27 {
			t.Fatalf("parsed %d expected codes from docs", len(expected))
		}
		for code := range expected {
			if !seen[code] {
				t.Fatalf("missing permission code %q", code)
			}
		}
	})

	t.Run("user info returns profile fields and home path", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/user/info", "", authHeader(access))
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
		var raw map[string]any
		if err := json.Unmarshal(res.Data, &raw); err != nil {
			t.Fatalf("decode user info: %v", err)
		}
		for _, key := range []string{"userId", "username", "realName", "avatar", "roles", "desc", "homePath"} {
			if _, ok := raw[key]; !ok {
				t.Fatalf("missing field %q in %s", key, res.Data)
			}
		}
		var info model.UserInfo
		if err := json.Unmarshal(res.Data, &info); err != nil {
			t.Fatalf("decode user info: %v", err)
		}
		if info.UserId <= 0 || info.Username != "admin" || info.RealName != "超级管理员" {
			t.Fatalf("unexpected user info: %+v", info)
		}
		if info.HomePath != "/dashboard/index" {
			t.Fatalf("homePath = %q", info.HomePath)
		}
		sort.Strings(info.Roles)
		if len(info.Roles) != 1 || info.Roles[0] != "super_admin" {
			t.Fatalf("roles = %v", info.Roles)
		}
	})

	t.Run("menu all returns vben route tree without buttons", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/menu/all", "", authHeader(access))
		if status != http.StatusOK {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 {
			t.Fatalf("unexpected response: %+v", res)
		}
		var records []*model.RouterRecord
		if err := json.Unmarshal(res.Data, &records); err != nil {
			t.Fatalf("decode menu tree %s: %v", res.Data, err)
		}
		if len(records) != 3 {
			t.Fatalf("top-level count = %d, want 3", len(records))
		}
		byName := map[string]*model.RouterRecord{}
		var walk func(*model.RouterRecord)
		walk = func(n *model.RouterRecord) {
			byName[n.Name] = n
			if strings.HasSuffix(n.Name, "List") || strings.HasSuffix(n.Name, "Create") || strings.HasSuffix(n.Name, "Update") || strings.HasSuffix(n.Name, "Delete") {
				t.Fatalf("button node leaked into menu tree: %s", n.Name)
			}
			for _, child := range n.Children {
				walk(child)
			}
		}
		for _, record := range records {
			walk(record)
		}
		for _, name := range []string{"Dashboard", "DashboardHome", "System", "SystemUser", "SystemRole", "SystemMenu", "SystemApi", "SystemDict", "Example", "ExampleArticle"} {
			if byName[name] == nil {
				t.Fatalf("missing menu node %q", name)
			}
		}
		dashboard := byName["Dashboard"]
		if dashboard.Path != "/dashboard" || dashboard.Redirect != "/dashboard/index" {
			t.Fatalf("dashboard = %+v", dashboard)
		}
		home := byName["DashboardHome"]
		if home.Path != "index" || home.Component != "/dashboard/index" {
			t.Fatalf("dashboard home = %+v", home)
		}
		if home.Meta == nil || home.Meta.Title != "DashboardHome" || !home.Meta.AffixTab || !home.Meta.KeepAlive {
			t.Fatalf("dashboard home meta = %+v", home.Meta)
		}
		system := byName["System"]
		if system.Path != "/system" || system.Redirect != "/system/user" || len(system.Children) != 5 {
			t.Fatalf("system = %+v", system)
		}
		if article := byName["ExampleArticle"]; article.Component != "/example/article/index" {
			t.Fatalf("article = %+v", article)
		}
		if records[0].Name != "Dashboard" || records[1].Name != "System" || records[2].Name != "Example" {
			t.Fatalf("top-level order = %s, %s, %s", records[0].Name, records[1].Name, records[2].Name)
		}
	})

	t.Run("protected routes require token", func(t *testing.T) {
		for _, path := range []string{"/api/v1/user/info", "/api/v1/menu/all", "/api/v1/auth/codes"} {
			status, _, body := doRouterRequest(t, http.MethodGet, base+path, "", nil)
			if status != http.StatusUnauthorized {
				t.Fatalf("%s status = %d, body = %s", path, status, body)
			}
			res := decodeRouterResponse(t, body)
			if res.Code != 40100 {
				t.Fatalf("%s response = %+v", path, res)
			}
		}
	})
}

func TestAuthRefreshAndLogout(t *testing.T) {
	base := startProductionTestServer(t)

	t.Run("refresh rotates tokens and rejects reused cookie", func(t *testing.T) {
		oldAccess, oldCookie := mustLogin(t, base, "admin", "123456")
		status, header, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", cookieHeader(oldCookie))
		if status != http.StatusOK {
			t.Fatalf("refresh status = %d, body = %s", status, body)
		}
		newAccess := strings.TrimSpace(string(body))
		if newAccess == "" || strings.HasPrefix(newAccess, "{") || strings.Count(newAccess, ".") != 2 {
			t.Fatalf("refresh must return raw access token, got %q", string(body))
		}
		if newAccess == oldAccess {
			t.Fatal("refresh returned the same access token")
		}
		newCookie := findRefreshCookie(t, header)
		if newCookie == nil || newCookie.Value == "" || newCookie.Value == oldCookie.Value {
			t.Fatalf("refresh must rotate refresh cookie: %v", header.Values("Set-Cookie"))
		}
		if newCookie.Path != "/api/v1/auth" || !newCookie.HttpOnly || newCookie.SameSite != http.SameSiteLaxMode {
			t.Fatalf("new refresh cookie attributes = %+v", newCookie)
		}

		status, _, body = doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", cookieHeader(oldCookie))
		if status != http.StatusUnauthorized {
			t.Fatalf("reused cookie status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40100 {
			t.Fatalf("reused cookie response = %+v", res)
		}

		status, _, body = doRouterRequest(t, http.MethodGet, base+"/api/v1/user/info", "", authHeader(newAccess))
		if status != http.StatusOK {
			t.Fatalf("new access token status = %d, body = %s", status, body)
		}
		if res := decodeRouterResponse(t, body); res.Code != 0 {
			t.Fatalf("new access token response = %+v", res)
		}

		status, header, body = doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", cookieHeader(newCookie))
		if status != http.StatusOK {
			t.Fatalf("second refresh status = %d, body = %s", status, body)
		}
		if len(strings.TrimSpace(string(body))) == 0 || strings.HasPrefix(strings.TrimSpace(string(body)), "{") {
			t.Fatalf("second refresh body = %q", string(body))
		}
		if findRefreshCookie(t, header) == nil {
			t.Fatal("second refresh did not set a new cookie")
		}
	})

	t.Run("logout clears cookie and revokes access and refresh tokens", func(t *testing.T) {
		access, cookie := mustLogin(t, base, "admin", "123456")
		header := cookieHeader(cookie)
		header["Authorization"] = "Bearer " + access
		status, respHeader, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/logout", "", header)
		if status != http.StatusOK {
			t.Fatalf("logout status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 || strings.TrimSpace(string(res.Data)) != "{}" {
			t.Fatalf("logout response = %+v data=%s", res, res.Data)
		}
		cleared := findRefreshCookie(t, respHeader)
		if cleared == nil {
			t.Fatalf("logout did not clear cookie: %v", respHeader.Values("Set-Cookie"))
		}
		if cleared.MaxAge >= 0 && !strings.Contains(strings.Join(respHeader.Values("Set-Cookie"), ";"), "Max-Age=0") {
			t.Fatalf("logout cookie not expired: %+v", cleared)
		}
		if cleared.Path != "/api/v1/auth" || !cleared.HttpOnly || cleared.SameSite != http.SameSiteLaxMode {
			t.Fatalf("cleared cookie attributes = %+v", cleared)
		}

		status, _, body = doRouterRequest(t, http.MethodGet, base+"/api/v1/user/info", "", authHeader(access))
		if status != http.StatusUnauthorized {
			t.Fatalf("revoked access status = %d, body = %s", status, body)
		}
		if res := decodeRouterResponse(t, body); res.Code != 40100 {
			t.Fatalf("revoked access response = %+v", res)
		}

		status, _, body = doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", cookieHeader(cookie))
		if status != http.StatusUnauthorized {
			t.Fatalf("revoked refresh status = %d, body = %s", status, body)
		}
		if res := decodeRouterResponse(t, body); res.Code != 40100 {
			t.Fatalf("revoked refresh response = %+v", res)
		}
	})

	t.Run("GET on login path is not a public route", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodGet, base+"/api/v1/auth/login", "", nil)
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 40400 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})
}
