package cmd

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// TestPRReviewUnregisteredRouteDenied 验证未登记 cl_api 的受保护路由默认拒绝，仅 loginOnly 白名单与 super_admin 例外。
func TestPRReviewUnregisteredRouteDenied(t *testing.T) {
	base, adminAccess := startRouterTestServer(t)
	adminHeader := authHeader(adminAccess)
	userRoleID := roleIDByCode(t, "user")
	username := fmt.Sprintf("pr_deny_%d", time.Now().UnixNano()%1000000000)
	user := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{userRoleID})
	t.Cleanup(func() {
		doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, user.Id), nil, adminHeader)
	})
	userAccess, _ := mustLogin(t, base, username, "secret123")
	userHeader := authHeader(userAccess)

	count, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/probe/protected").Count()
	if err != nil {
		t.Fatalf("query probe api: %v", err)
	}
	if count != 0 {
		t.Fatalf("probe route unexpectedly registered in cl_api: %d", count)
	}

	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/probe/protected", nil, userHeader)
	assertAPIError(t, status, res, http.StatusForbidden, 40300)

	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/probe/protected", nil, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("super_admin should access probe route: status=%d res=%+v", status, res)
	}

	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/stats", nil, userHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("login-only route should remain accessible: status=%d res=%+v", status, res)
	}
}
