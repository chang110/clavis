package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

func TestPRReviewLiveAuthorization(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)
	adminRoleID := roleIDByCode(t, "admin")
	userRoleID := roleIDByCode(t, "user")
	superRoleID := roleIDByCode(t, "super_admin")
	suffix := time.Now().UnixNano() % 1000000000

	// 确保 /system/users 已登记到 cl_api 且仅 admin 角色绑定，使角色变更后的 403 断言可验证；若测试前已由其他用例同步则复用。
	apiIDValue, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/system/users").Value("id")
	if err != nil {
		t.Fatalf("query users api: %v", err)
	}
	if apiIDValue.IsEmpty() {
		apiID, err := g.DB().Model("cl_api").Data(g.Map{"name": "用户列表", "method": http.MethodGet, "path": "/api/v1/system/users", "group": "system"}).InsertAndGetId()
		if err != nil {
			t.Fatalf("insert users api: %v", err)
		}
		if _, err := g.DB().Model("cl_role_api").Data(g.Map{"role_id": adminRoleID, "api_id": apiID}).Insert(); err != nil {
			t.Fatalf("bind users api to admin role: %v", err)
		}
		t.Cleanup(func() {
			_, _ = g.DB().Model("cl_role_api").Where("api_id", apiID).Delete()
			_, _ = g.DB().Model("cl_api").Where("id", apiID).Delete()
		})
	}

	cleanupUser := func(id int64) {
		if id > 0 {
			doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, id), nil, adminHeader)
		}
	}

	t.Run("disabled deleted and role-changed users lose access immediately", func(t *testing.T) {
		username := fmt.Sprintf("pr_auth_%d", suffix)
		user := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{adminRoleID})
		t.Cleanup(func() { cleanupUser(user.Id) })
		access, _ := mustLogin(t, base, username, "secret123")
		header := authHeader(access)
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("admin role should access users: status=%d res=%+v", status, res)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, user.Id), map[string]any{"status": 0}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("disable user: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, header)
		if status != http.StatusUnauthorized || res.Code != 40100 {
			t.Fatalf("disabled user token should be rejected: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/user/info", nil, header)
		if status != http.StatusUnauthorized || res.Code != 40100 {
			t.Fatalf("disabled user login-only route should be rejected: status=%d res=%+v", status, res)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, user.Id), map[string]any{"status": 1}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("re-enable user: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("re-enabled user token should work: status=%d res=%+v", status, res)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d", base, user.Id), map[string]any{
			"nickname": "review", "status": 1, "roleIds": []int64{userRoleID},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("change roles: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, header)
		if status != http.StatusForbidden || res.Code != 40300 {
			t.Fatalf("removed role should be enforced on existing token: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/stats", nil, header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("login-only route should still work for user role: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, user.Id), map[string]any{"status": 0}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("disable user again: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/stats", nil, header)
		if status != http.StatusUnauthorized || res.Code != 40100 {
			t.Fatalf("disabled user login-only route should be rejected: status=%d res=%+v", status, res)
		}
	})

	t.Run("disabled super_admin bypass is rejected", func(t *testing.T) {
		username := fmt.Sprintf("pr_super_%d", suffix)
		user := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{superRoleID})
		t.Cleanup(func() { cleanupUser(user.Id) })
		access, _ := mustLogin(t, base, username, "secret123")
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, authHeader(access))
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("super_admin should access users: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, user.Id), map[string]any{"status": 0}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("disable super_admin: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, authHeader(access))
		if status != http.StatusUnauthorized || res.Code != 40100 {
			t.Fatalf("disabled super_admin token should be rejected: status=%d res=%+v", status, res)
		}
	})

	t.Run("soft-deleted user token is rejected", func(t *testing.T) {
		username := fmt.Sprintf("pr_del_%d", suffix)
		user := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{userRoleID})
		access, _ := mustLogin(t, base, username, "secret123")
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/user/info", nil, authHeader(access))
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("user info before delete: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, user.Id), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete user: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/user/info", nil, authHeader(access))
		if status != http.StatusUnauthorized || res.Code != 40100 {
			t.Fatalf("deleted user token should be rejected: status=%d res=%+v", status, res)
		}
	})
}

func TestPRReviewDictUpdateStatusRequired(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)
	suffix := time.Now().UnixNano() % 1000000000
	code := fmt.Sprintf("pr_dict_%d", suffix)

	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-types", map[string]any{
		"code": code, "name": "评审字典",
	}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("create dict type: status=%d res=%+v", status, res)
	}
	typeItem := decodeDictTypeItem(t, res.Data)
	t.Cleanup(func() {
		doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, typeItem.Id), nil, adminHeader)
	})
	if typeItem.Status != 1 {
		t.Fatalf("created type status = %d, want 1", typeItem.Status)
	}

	status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, typeItem.Id), map[string]any{
		"code": code, "name": "评审字典",
	}, adminHeader)
	if status != http.StatusBadRequest || res.Code != 40000 {
		t.Fatalf("type update without status should fail: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
	types := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&keyword="+code)
	if got := findDictTypeByCode(types.List, code); got == nil || got.Status != 1 {
		t.Fatalf("type status should remain 1 after rejected update: %+v", got)
	}

	status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-data", map[string]any{
		"typeCode": code, "label": "选项", "value": "a", "sort": 1,
	}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("create dict data: status=%d res=%+v", status, res)
	}
	dataItem := decodeDictDataItem(t, res.Data)
	if dataItem.Status != 1 {
		t.Fatalf("created data status = %d, want 1", dataItem.Status)
	}

	status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, dataItem.Id), map[string]any{
		"typeCode": code, "label": "选项", "value": "a", "sort": 1,
	}, adminHeader)
	if status != http.StatusBadRequest || res.Code != 40000 {
		t.Fatalf("data update without status should fail: status=%d res=%+v", status, res)
	}
	hasChineseMessage(t, res.Message)
	data := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode="+code)
	if data.Total != 1 || len(data.List) != 1 || data.List[0].Status != 1 || data.List[0].Label != "选项" {
		t.Fatalf("data should remain enabled after rejected update: %+v", data)
	}
}

func TestPRReviewBuiltinRoleDeletion(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	for _, code := range []string{"super_admin", "admin", "user"} {
		roleID := roleIDByCode(t, code)
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d", base, roleID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get role %s: status=%d res=%+v", code, status, res)
		}
		var role model.RoleItem
		if err := json.Unmarshal(res.Data, &role); err != nil {
			t.Fatalf("decode role %s: %v", code, err)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d", base, roleID), map[string]any{
			"code": code + "_renamed", "name": role.Name, "sort": role.Sort, "status": role.Status,
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("rename builtin role %s: status=%d res=%+v", code, status, res)
		}
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/roles/%d", base, roleID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("delete builtin role %s: status=%d res=%+v", code, status, res)
		}
		hasChineseMessage(t, res.Message)
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d", base, roleID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("builtin role %s should remain: status=%d res=%+v", code, status, res)
		}
	}
}

func TestPRReviewUsernameTrimLength(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)
	suffix := time.Now().UnixNano() % 1000000000

	t.Cleanup(func() {
		_, _ = g.DB().Model("cl_user").Unscoped().WhereIn("username", []string{"a", "ab"}).Delete()
	})
	for _, username := range []string{" a ", " ab ", "   "} {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": username, "password": "secret123", "roleIds": []int64{roleIDByCode(t, "user")},
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 {
			t.Fatalf("trimmed too-short username %q should fail: status=%d res=%+v", username, status, res)
		}
		hasChineseMessage(t, res.Message)
	}

	validName := fmt.Sprintf("pr_trim_%d", suffix)
	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
		"username": "  " + validName + "  ", "password": "secret123", "roleIds": []int64{roleIDByCode(t, "user")},
	}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("trimmed valid username: status=%d res=%+v", status, res)
	}
	item := decodeUserItem(t, res.Data)
	t.Cleanup(func() {
		doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, item.Id), nil, adminHeader)
	})
	if item.Username != validName {
		t.Fatalf("saved username = %q, want trimmed %q", item.Username, validName)
	}
}
