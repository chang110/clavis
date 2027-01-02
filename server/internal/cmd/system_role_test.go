package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

func decodeRoleItem(t *testing.T, data json.RawMessage) model.RoleItem {
	t.Helper()
	var item model.RoleItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode role item %s: %v", data, err)
	}
	return item
}

func decodeRoleList(t *testing.T, data json.RawMessage) model.RoleListResult {
	t.Helper()
	var list model.RoleListResult
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("decode role list %s: %v", data, err)
	}
	return list
}

func decodeRoleMenus(t *testing.T, data json.RawMessage) model.RoleMenusResult {
	t.Helper()
	var result model.RoleMenusResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode role menus %s: %v", data, err)
	}
	return result
}

func decodeRoleApis(t *testing.T, data json.RawMessage) model.RoleApisResult {
	t.Helper()
	var result model.RoleApisResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode role apis %s: %v", data, err)
	}
	return result
}

func assertInt64Slice(t *testing.T, label string, got, want []int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v", label, got, want)
		}
	}
}

func TestSystemRole(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	listRoles := func(query string) model.RoleListResult {
		t.Helper()
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/roles"+query, nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("list roles%s: status=%d res=%+v data=%s", query, status, res, res.Data)
		}
		return decodeRoleList(t, res.Data)
	}

	t.Run("list sorting paging and filters", func(t *testing.T) {
		list := listRoles("?page=1&pageSize=100")
		if len(list.List) < 3 {
			t.Fatalf("seeded roles missing: %+v", list)
		}
		codes := []string{list.List[0].Code, list.List[1].Code, list.List[2].Code}
		if codes[0] != "super_admin" || codes[1] != "admin" || codes[2] != "user" {
			t.Fatalf("seeded role order = %v, want [super_admin admin user]", codes)
		}
		for i := 1; i < len(list.List); i++ {
			prev, cur := list.List[i-1], list.List[i]
			if prev.Sort > cur.Sort || (prev.Sort == cur.Sort && prev.Id > cur.Id) {
				t.Fatalf("roles not ordered by sort asc,id asc: %+v then %+v", prev, cur)
			}
		}
		if list.Page != 1 || list.PageSize != 100 || list.Total < 3 {
			t.Fatalf("page metadata wrong: %+v", list)
		}
		paged := listRoles("?page=1&pageSize=2")
		if len(paged.List) != 2 || paged.PageSize != 2 || paged.Total != list.Total {
			t.Fatalf("paged roles wrong: %+v", paged)
		}
		filtered := listRoles("?page=1&pageSize=100&keyword=user")
		if len(filtered.List) != 1 || filtered.List[0].Code != "user" {
			t.Fatalf("keyword filter wrong: %+v", filtered)
		}
		byAdmin := listRoles("?page=1&pageSize=100&keyword=admin")
		if len(byAdmin.List) != 2 || byAdmin.List[0].Code != "super_admin" || byAdmin.List[1].Code != "admin" {
			t.Fatalf("keyword admin should match code substring in super_admin and admin: %+v", byAdmin)
		}
		byName := listRoles("?page=1&pageSize=100&keyword=超级")
		if len(byName.List) != 1 || byName.List[0].Code != "super_admin" {
			t.Fatalf("keyword name filter wrong: %+v", byName)
		}
	})

	var editorID int64
	t.Run("create and duplicate code", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/roles", map[string]any{
			"code": "editor", "name": "编辑", "sort": 5, "remark": "测试角色",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create role: status=%d res=%+v data=%s", status, res, res.Data)
		}
		item := decodeRoleItem(t, res.Data)
		if item.Id <= 0 || item.Code != "editor" || item.Name != "编辑" || item.Sort != 5 || item.Status != 1 {
			t.Fatalf("created role unexpected: %+v", item)
		}
		editorID = item.Id
		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/roles", map[string]any{
			"code": "editor", "name": "重复角色",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("duplicate code: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/roles", map[string]any{
			"name": "缺少编码",
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 {
			t.Fatalf("missing code: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/roles", map[string]any{
			"code": "missing-name",
		}, adminHeader)
		if status != http.StatusBadRequest || res.Code != 40000 {
			t.Fatalf("missing name: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)
	})

	t.Run("get and update", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get role: status=%d res=%+v", status, res)
		}
		if got := decodeRoleItem(t, res.Data); got.Id != editorID || got.Code != "editor" {
			t.Fatalf("get role item wrong: %+v", got)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d", base, editorID), map[string]any{
			"code": "editor2", "name": "编辑2", "sort": 7, "status": 0, "remark": "已更新",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update role: status=%d res=%+v data=%s", status, res, res.Data)
		}
		item := decodeRoleItem(t, res.Data)
		if item.Code != "editor2" || item.Name != "编辑2" || item.Sort != 7 || item.Status != 0 || item.Remark != "已更新" {
			t.Fatalf("updated role unexpected: %+v", item)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d", base, editorID), map[string]any{
			"code": "admin", "name": "编辑2", "sort": 7, "status": 0,
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("duplicate code on update: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		filtered := listRoles("?page=1&pageSize=100&keyword=editor2")
		if len(filtered.List) != 1 || filtered.List[0].Id != editorID || filtered.List[0].Status != 0 {
			t.Fatalf("updated role not found by keyword: %+v", filtered)
		}
		disabled := listRoles("?page=1&pageSize=100&keyword=editor2&status=0")
		if len(disabled.List) != 1 {
			t.Fatalf("status=0 filter missing editor2: %+v", disabled)
		}
		enabled := listRoles("?page=1&pageSize=100&keyword=editor2&status=1")
		if len(enabled.List) != 0 {
			t.Fatalf("status=1 filter should exclude editor2: %+v", enabled)
		}
	})

	t.Run("built-in super_admin protections", func(t *testing.T) {
		superID := roleIDByCode(t, "super_admin")
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d", base, superID), map[string]any{
			"code": "root", "name": "超级管理员", "sort": 0, "status": 1,
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("change super_admin code: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/roles/%d", base, superID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("delete super_admin: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)
	})

	t.Run("menu assignments", func(t *testing.T) {
		rows, err := g.DB().Model("cl_menu").Order("id ASC").Limit(3).All()
		if err != nil {
			t.Fatalf("query seed menus: %v", err)
		}
		if len(rows) < 3 {
			t.Fatalf("seeded menus missing: %d", len(rows))
		}
		menuIDs := []int64{rows[0]["id"].Int64(), rows[1]["id"].Int64(), rows[2]["id"].Int64()}

		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d/menus", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get menus: status=%d res=%+v", status, res)
		}
		if got := decodeRoleMenus(t, res.Data); len(got.MenuIds) != 0 {
			t.Fatalf("initial role menus should be empty: %v", got.MenuIds)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d/menus", base, editorID), map[string]any{
			"menuIds": []int64{menuIDs[2], menuIDs[0], 99999999, menuIDs[2], menuIDs[1]},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update menus: status=%d res=%+v data=%s", status, res, res.Data)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d/menus", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get updated menus: status=%d res=%+v", status, res)
		}
		assertInt64Slice(t, "menuIds", decodeRoleMenus(t, res.Data).MenuIds, menuIDs)

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d/menus", base, editorID), map[string]any{
			"menuIds": []int64{menuIDs[1], menuIDs[2]},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("replace menus: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d/menus", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get replaced menus: status=%d res=%+v", status, res)
		}
		assertInt64Slice(t, "replaced menuIds", decodeRoleMenus(t, res.Data).MenuIds, []int64{menuIDs[1], menuIDs[2]})
	})

	var apiIDs []int64
	t.Run("api assignments", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			result, err := g.DB().Model("cl_api").Data(g.Map{
				"name":   fmt.Sprintf("角色测试接口%d", i+1),
				"method": "POST",
				"path":   fmt.Sprintf("/api/v1/probe/role-test-%d", i+1),
				"group":  "probe",
				"remark": "role assignment test",
			}).Insert()
			if err != nil {
				t.Fatalf("insert test api %d: %v", i, err)
			}
			id, err := result.LastInsertId()
			if err != nil {
				t.Fatalf("test api id: %v", err)
			}
			apiIDs = append(apiIDs, id)
		}
		sort.Slice(apiIDs, func(i, j int) bool { return apiIDs[i] < apiIDs[j] })

		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d/apis", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get apis: status=%d res=%+v", status, res)
		}
		if got := decodeRoleApis(t, res.Data); len(got.ApiIds) != 0 {
			t.Fatalf("initial role apis should be empty: %v", got.ApiIds)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d/apis", base, editorID), map[string]any{
			"apiIds": []int64{apiIDs[2], apiIDs[0], 99999999, apiIDs[0], apiIDs[1]},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update apis: status=%d res=%+v data=%s", status, res, res.Data)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d/apis", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get updated apis: status=%d res=%+v", status, res)
		}
		assertInt64Slice(t, "apiIds", decodeRoleApis(t, res.Data).ApiIds, apiIDs)

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/roles/%d/apis", base, editorID), map[string]any{
			"apiIds": []int64{apiIDs[1], apiIDs[2]},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("replace apis: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d/apis", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get replaced apis: status=%d res=%+v", status, res)
		}
		assertInt64Slice(t, "replaced apiIds", decodeRoleApis(t, res.Data).ApiIds, apiIDs[1:])
	})

	t.Run("not found targets", func(t *testing.T) {
		missing := 99999999
		cases := []struct {
			method, path string
			payload      any
		}{
			{http.MethodGet, "/api/v1/system/roles/99999999", nil},
			{http.MethodPut, "/api/v1/system/roles/99999999", map[string]any{"code": "x", "name": "x", "sort": 1, "status": 1}},
			{http.MethodDelete, "/api/v1/system/roles/99999999", nil},
			{http.MethodGet, "/api/v1/system/roles/99999999/menus", nil},
			{http.MethodPut, "/api/v1/system/roles/99999999/menus", map[string]any{"menuIds": []int64{}}},
			{http.MethodGet, "/api/v1/system/roles/99999999/apis", nil},
			{http.MethodPut, "/api/v1/system/roles/99999999/apis", map[string]any{"apiIds": []int64{}}},
		}
		for _, tc := range cases {
			status, _, res := doSystemRequest(t, tc.method, base+tc.path, tc.payload, adminHeader)
			if status != http.StatusNotFound || res.Code != 40400 {
				t.Fatalf("%s %s missing role: status=%d res=%+v (missing=%d)", tc.method, tc.path, status, res, missing)
			}
			hasChineseMessage(t, res.Message)
		}
	})

	t.Run("delete cleans bindings", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": "task5_role_user", "password": "secret123", "nickname": "角色测试用户", "roleIds": []int64{editorID},
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create user with editor role: status=%d res=%+v data=%s", status, res, res.Data)
		}

		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/roles/%d", base, editorID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete role: status=%d res=%+v data=%s", status, res, res.Data)
		}
		checks := []struct {
			table string
			col   string
		}{
			{"cl_role", "id"},
			{"cl_user_role", "role_id"},
			{"cl_role_menu", "role_id"},
			{"cl_role_api", "role_id"},
		}
		for _, c := range checks {
			count, err := g.DB().Model(c.table).Where(c.col, editorID).Count()
			if err != nil {
				t.Fatalf("count %s: %v", c.table, err)
			}
			if count != 0 {
				t.Fatalf("%s still has %d rows for deleted role", c.table, count)
			}
		}
		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/system/roles/%d", base, editorID), nil, adminHeader)
		if status != http.StatusNotFound || res.Code != 40400 {
			t.Fatalf("deleted role still available: status=%d res=%+v", status, res)
		}
		if list := listRoles("?page=1&pageSize=100&keyword=editor2"); list.Total != 0 {
			t.Fatalf("deleted role still listed: %+v", list)
		}
	})
}
