package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

func TestPRReviewProtectBuiltinAdminAccess(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	// 禁止禁用 super_admin 角色，否则唯一内置管理员会失去全部权限绕过且无法在 API 内恢复。
	superRoleID := roleIDByCode(t, "super_admin")
	status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d", base, superRoleID), nil, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("get super_admin role: status=%d res=%+v", status, res)
	}
	var role model.RoleItem
	if err := json.Unmarshal(res.Data, &role); err != nil {
		t.Fatalf("decode super_admin role: %v", err)
	}
	status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d", base, superRoleID), map[string]any{
		"code": "super_admin", "name": role.Name, "sort": role.Sort, "status": 0, "remark": role.Remark,
	}, adminHeader)
	if status != http.StatusOK || res.Code != 10000 {
		t.Fatalf("disabling super_admin role should be rejected: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
	status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d", base, superRoleID), nil, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("get super_admin role after rejected update: status=%d res=%+v", status, res)
	}
	if err := json.Unmarshal(res.Data, &role); err != nil {
		t.Fatalf("decode super_admin role after rejected update: %v", err)
	}
	if role.Status != 1 {
		t.Fatalf("super_admin role status = %d, want 1", role.Status)
	}

	// 禁止禁用内置 admin 账号（完整更新与启停用两个入口都要拦截）。
	adminIDValue, err := g.DB().Model("cl_user").Where("username", "admin").Value("id")
	if err != nil {
		t.Fatalf("query admin user: %v", err)
	}
	adminID := adminIDValue.Int64()
	status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d", base, adminID), map[string]any{
		"nickname": "超级管理员", "status": 0,
	}, adminHeader)
	if status != http.StatusOK || res.Code != 10000 {
		t.Fatalf("disabling builtin admin via update should be rejected: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
	status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, adminID), map[string]any{"status": 0}, adminHeader)
	if status != http.StatusOK || res.Code != 10000 {
		t.Fatalf("disabling builtin admin via status endpoint should be rejected: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
	statusValue, err := g.DB().Model("cl_user").Where("id", adminID).Value("status")
	if err != nil {
		t.Fatalf("query admin status: %v", err)
	}
	if statusValue.Int() != 1 {
		t.Fatalf("builtin admin status = %d, want 1", statusValue.Int())
	}
	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("builtin admin should remain authorized: status=%d res=%+v", status, res)
	}
}
