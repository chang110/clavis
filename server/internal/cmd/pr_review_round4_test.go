package cmd

import (
	"net/http"
	"strings"
	"testing"
)

// TestPRReviewLogoutWithoutValidAccessToken 覆盖 PR 评审意见：access token 缺失或失效时，
// 登出仍应基于 refresh Cookie 撤销会话并清除 Cookie；无令牌时同样幂等成功。
func TestPRReviewLogoutWithoutValidAccessToken(t *testing.T) {
	base := startProductionTestServer(t)

	t.Run("invalid access token with valid refresh cookie still revokes session", func(t *testing.T) {
		_, cookie := mustLogin(t, base, "admin", "123456")
		header := cookieHeader(cookie)
		header["Authorization"] = "Bearer expired-or-invalid"
		status, respHeader, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/logout", "", header)
		if status != http.StatusOK {
			t.Fatalf("logout status = %d, body = %s", status, body)
		}
		res := decodeRouterResponse(t, body)
		if res.Code != 0 || strings.TrimSpace(string(res.Data)) != "{}" {
			t.Fatalf("logout response = %+v data=%s", res, res.Data)
		}
		if findRefreshCookie(t, respHeader) == nil {
			t.Fatalf("logout did not clear cookie: %v", respHeader.Values("Set-Cookie"))
		}
		status, _, body = doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", cookieHeader(cookie))
		if status != http.StatusUnauthorized {
			t.Fatalf("refresh with revoked cookie status = %d, body = %s", status, body)
		}
	})

	t.Run("missing access token with valid refresh cookie still revokes session", func(t *testing.T) {
		_, cookie := mustLogin(t, base, "admin", "123456")
		status, respHeader, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/logout", "", cookieHeader(cookie))
		if status != http.StatusOK {
			t.Fatalf("logout status = %d, body = %s", status, body)
		}
		if res := decodeRouterResponse(t, body); res.Code != 0 {
			t.Fatalf("logout response = %+v", res)
		}
		if findRefreshCookie(t, respHeader) == nil {
			t.Fatalf("logout did not clear cookie: %v", respHeader.Values("Set-Cookie"))
		}
		status, _, body = doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/refresh", "", cookieHeader(cookie))
		if status != http.StatusUnauthorized {
			t.Fatalf("refresh with revoked cookie status = %d, body = %s", status, body)
		}
	})

	t.Run("logout without tokens is idempotent", func(t *testing.T) {
		status, _, body := doRouterRequest(t, http.MethodPost, base+"/api/v1/auth/logout", "", nil)
		if status != http.StatusOK {
			t.Fatalf("logout status = %d, body = %s", status, body)
		}
		if res := decodeRouterResponse(t, body); res.Code != 0 {
			t.Fatalf("logout response = %+v", res)
		}
	})
}
