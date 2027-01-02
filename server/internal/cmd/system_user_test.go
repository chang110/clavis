package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

func doSystemRequest(t *testing.T, method, url string, payload any, header map[string]string) (int, http.Header, apiResponse) {
	t.Helper()
	body := ""
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = string(b)
	}
	h := map[string]string{"Content-Type": "application/json"}
	for k, v := range header {
		h[k] = v
	}
	status, respHeader, raw := doRouterRequest(t, method, url, body, h)
	if len(raw) == 0 {
		return status, respHeader, apiResponse{}
	}
	return status, respHeader, decodeRouterResponse(t, raw)
}

func decodeUserItem(t *testing.T, data json.RawMessage) model.UserItem {
	t.Helper()
	if strings.Contains(string(data), "\"password\"") {
		t.Fatalf("user response leaks password: %s", data)
	}
	var item model.UserItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode user item %s: %v", data, err)
	}
	return item
}

func roleIDByCode(t *testing.T, code string) int64 {
	t.Helper()
	v, err := g.DB().Model("cl_role").Where("code", code).Value("id")
	if err != nil {
		t.Fatalf("query role %s: %v", code, err)
	}
	if v.IsEmpty() {
		t.Fatalf("role %s not found", code)
	}
	return v.Int64()
}

func hasChineseMessage(t *testing.T, message string) {
	t.Helper()
	if !regexp.MustCompile(`\p{Han}`).MatchString(message) {
		t.Fatalf("message %q does not contain Chinese text", message)
	}
}

type createdUserItem struct {
	Id int64 `json:"id"`
}

func loginDecoded(t *testing.T, base, username, password string) (int, http.Header, apiResponse) {
	t.Helper()
	status, header, body := doLogin(t, base, username, password)
	return status, header, decodeRouterResponse(t, body)
}

func mustCreateUser(t *testing.T, base, access, username, password string, roleIDs []int64) model.UserItem {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
		"username": username,
		"password": password,
		"nickname": "测试用户",
		"roleIds":  roleIDs,
	}, authHeader(access))
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("create user %s: status=%d res=%+v data=%s", username, status, res, res.Data)
	}
	return decodeUserItem(t, res.Data)
}

func TestSystemUser(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	userRoleID := roleIDByCode(t, "user")
	superAdminRoleID := roleIDByCode(t, "super_admin")
	adminRoleID := roleIDByCode(t, "admin")

	adminItem := func() model.UserItem {
		t.Helper()
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users?page=1&pageSize=20&keyword=admin", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("list admin: status=%d res=%+v data=%s", status, res, res.Data)
		}
		var list model.UserListResult
		if err := json.Unmarshal(res.Data, &list); err != nil {
			t.Fatalf("decode user list: %v", err)
		}
		if list.Page != 1 || list.PageSize != 20 || list.Total < 1 {
			t.Fatalf("unexpected page metadata: %+v", list)
		}
		for _, item := range list.List {
			if item.Username == "admin" {
				return *item
			}
		}
		t.Fatalf("admin not in user list: %+v", list.List)
		return model.UserItem{}
	}()
	if adminItem.Nickname != "超级管理员" || !containsInt64(adminItem.RoleIds, superAdminRoleID) {
		t.Fatalf("unexpected admin item: %+v", adminItem)
	}
	adminID := adminItem.Id

	t.Run("list users returns pagination without password", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users?page=0&pageSize=1000", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("status=%d res=%+v data=%s", status, res, res.Data)
		}
		if strings.Contains(string(res.Data), "\"password\"") {
			t.Fatalf("list response leaks password: %s", res.Data)
		}
		var list model.UserListResult
		if err := json.Unmarshal(res.Data, &list); err != nil {
			t.Fatalf("decode user list: %v", err)
		}
		if list.Page != 1 || list.PageSize != 100 || list.Total < 1 || len(list.List) == 0 {
			t.Fatalf("unexpected list result: %+v", list)
		}
	})

	var userID int64
	t.Run("create user returns item with roleIds", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": "task4_user",
			"password": "secret123",
			"nickname": "测试用户",
			"avatar":   "https://example.com/a.png",
			"email":    "task4@example.com",
			"phone":    "13800000001",
			"remark":   "created in test",
			"roleIds":  []int64{userRoleID},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("status=%d res=%+v data=%s", status, res, res.Data)
		}
		item := decodeUserItem(t, res.Data)
		if item.Id <= 0 || item.Username != "task4_user" || item.Nickname != "测试用户" || item.Status != 1 {
			t.Fatalf("unexpected created item: %+v", item)
		}
		if len(item.RoleIds) != 1 || item.RoleIds[0] != userRoleID {
			t.Fatalf("roleIds = %v, want [%d]", item.RoleIds, userRoleID)
		}
		userID = item.Id
	})

	t.Run("duplicate username returns business error", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": "task4_user", "password": "secret123", "roleIds": []int64{userRoleID},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 || res.Message == "" {
			t.Fatalf("status=%d res=%+v", status, res)
		}
	})

	t.Run("create validates username and password", func(t *testing.T) {
		cases := []map[string]any{
			{"password": "secret123"},
			{"username": "task4_invalid1"},
			{"username": "task4_invalid2", "password": "123"},
		}
		for _, payload := range cases {
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("payload=%v status=%d res=%+v", payload, status, res)
			}
			hasChineseMessage(t, res.Message)
		}
	})

	t.Run("create rejects nonexistent roles", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": "task4_badrole", "password": "secret123", "roleIds": []int64{99999999},
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 || !strings.Contains(res.Message, "角色不存在") {
			t.Fatalf("status=%d res=%+v", status, res)
		}
	})

	t.Run("get user detail returns roleIds", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/users/%d", base, userID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("status=%d res=%+v data=%s", status, res, res.Data)
		}
		item := decodeUserItem(t, res.Data)
		if item.Id != userID || len(item.RoleIds) != 1 || item.RoleIds[0] != userRoleID {
			t.Fatalf("unexpected detail: %+v", item)
		}
	})

	t.Run("update user fields and roleIds without changing username or password", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d", base, userID), map[string]any{
			"nickname": "已更新昵称",
			"avatar":   "",
			"email":    "updated@example.com",
			"phone":    "13900000001",
			"status":   1,
			"remark":   "updated",
			"roleIds":  []int64{userRoleID},
			"username": "hacked",
			"password": "hacked123",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("status=%d res=%+v data=%s", status, res, res.Data)
		}
		item := decodeUserItem(t, res.Data)
		if item.Username != "task4_user" || item.Nickname != "已更新昵称" || item.Email != "updated@example.com" || item.Phone != "13900000001" || item.Status != 1 || item.Remark != "updated" {
			t.Fatalf("unexpected updated item: %+v", item)
		}
		if status, _, res := loginDecoded(t, base, "task4_user", "secret123"); status != http.StatusOK || res.Code != 0 {
			t.Fatalf("old password should still work after update: status=%d res=%+v", status, res)
		}
		if _, _, res := loginDecoded(t, base, "hacked", "hacked123"); res.Code != 10000 {
			t.Fatalf("username/password must not be changed by update: %+v", res)
		}
	})

	t.Run("admin must keep super_admin role", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d", base, adminID), map[string]any{
			"nickname": "超级管理员",
			"email":    "",
			"phone":    "",
			"status":   1,
			"remark":   "内置管理员账号",
			"roleIds":  []int64{adminRoleID, userRoleID},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 || res.Message == "" {
			t.Fatalf("status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/users/%d", base, adminID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get admin after rejected update: status=%d res=%+v", status, res)
		}
		item := decodeUserItem(t, res.Data)
		if !containsInt64(item.RoleIds, superAdminRoleID) {
			t.Fatalf("admin lost super_admin after rejected update: %+v", item)
		}
	})

	t.Run("reset password changes login password", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/password", base, userID), map[string]any{"password": "newpass123"}, adminHeader)
		if status != http.StatusOK || res.Code != 0 || string(res.Data) != "{}" {
			t.Fatalf("status=%d res=%+v data=%s", status, res, res.Data)
		}
		if _, _, res := loginDecoded(t, base, "task4_user", "secret123"); res.Code != 10000 {
			t.Fatalf("old password should fail: %+v", res)
		}
		if status, _, res := loginDecoded(t, base, "task4_user", "newpass123"); status != http.StatusOK || res.Code != 0 {
			t.Fatalf("new password should work: status=%d res=%+v", status, res)
		}
	})

	t.Run("update status disables and enables login", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, userID), map[string]any{"status": 0}, adminHeader)
		if status != http.StatusOK || res.Code != 0 || string(res.Data) != "{}" {
			t.Fatalf("disable: status=%d res=%+v data=%s", status, res, res.Data)
		}
		if _, _, res := loginDecoded(t, base, "task4_user", "newpass123"); res.Code != 10000 || !strings.Contains(res.Message, "禁用") {
			t.Fatalf("disabled login should fail: %+v", res)
		}
		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, userID), map[string]any{"status": 1}, adminHeader)
		if status != http.StatusOK || res.Code != 0 || string(res.Data) != "{}" {
			t.Fatalf("enable: status=%d res=%+v data=%s", status, res, res.Data)
		}
		if status, _, res := loginDecoded(t, base, "task4_user", "newpass123"); status != http.StatusOK || res.Code != 0 {
			t.Fatalf("enabled login should work: status=%d res=%+v", status, res)
		}
	})

	t.Run("cannot delete self", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, adminID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 10000 || res.Message == "" {
			t.Fatalf("status=%d res=%+v", status, res)
		}
	})

	t.Run("cannot delete built-in admin even as another super_admin", func(t *testing.T) {
		superUser := mustCreateUser(t, base, adminAccess, "task4_super", "secret123", []int64{superAdminRoleID})
		if superUser.Username != "task4_super" || !containsInt64(superUser.RoleIds, superAdminRoleID) {
			t.Fatalf("unexpected second super admin: %+v", superUser)
		}
		superAccess, _ := mustLogin(t, base, "task4_super", "secret123")
		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, adminID), nil, authHeader(superAccess))
		if status != http.StatusOK || res.Code != 10000 || res.Message == "" {
			t.Fatalf("delete admin: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/users/%d", base, adminID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("admin should still exist: status=%d res=%+v", status, res)
		}
	})

	t.Run("deleted user is soft deleted and keeps username occupied", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, userID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 || string(res.Data) != "{}" {
			t.Fatalf("status=%d res=%+v data=%s", status, res, res.Data)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/users/%d", base, userID), nil, adminHeader)
		if status != http.StatusNotFound || res.Code != 40400 {
			t.Fatalf("get deleted: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d", base, userID), map[string]any{"nickname": "x", "status": 1}, adminHeader)
		if status != http.StatusNotFound || res.Code != 40400 {
			t.Fatalf("update deleted: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users?keyword=task4_user", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("list: status=%d res=%+v", status, res)
		}
		var list model.UserListResult
		if err := json.Unmarshal(res.Data, &list); err != nil {
			t.Fatalf("decode list: %v", err)
		}
		if list.Total != 0 || len(list.List) != 0 {
			t.Fatalf("deleted user still in list: %+v", list)
		}
		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": "task4_user", "password": "secret123", "roleIds": []int64{userRoleID},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("recreate deleted username: status=%d res=%+v", status, res)
		}
		if _, _, res := loginDecoded(t, base, "task4_user", "newpass123"); res.Code != 10000 {
			t.Fatalf("deleted user login should fail: %+v", res)
		}
	})

	t.Run("nonexistent user returns 404 for detail update delete password and status", func(t *testing.T) {
		const missingID = 99999999
		requests := []struct {
			method  string
			url     string
			payload any
		}{
			{http.MethodGet, fmt.Sprintf("%s/api/v1/system/users/%d", base, missingID), nil},
			{http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d", base, missingID), map[string]any{"nickname": "x", "status": 1}},
			{http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, missingID), nil},
			{http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/password", base, missingID), map[string]any{"password": "secret123"}},
			{http.MethodPut, fmt.Sprintf("%s/api/v1/system/users/%d/status", base, missingID), map[string]any{"status": 0}},
		}
		for _, req := range requests {
			status, _, res := doSystemRequest(t, req.method, req.url, req.payload, adminHeader)
			if status != http.StatusNotFound || res.Code != 40400 {
				t.Fatalf("%s %s: status=%d res=%+v", req.method, req.url, status, res)
			}
		}
	})
}

func containsInt64(values []int64, target int64) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
