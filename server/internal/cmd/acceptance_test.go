// 约定：验收测试，覆盖设计文档 §6.4 只读角色场景。
// 职责：通过真实路由与临时 SQLite 验证只读角色的菜单、权限码、API 授权与拒绝路径。
// 该改哪里：接口或权限语义变更时同步本用例与 docs/permissions.md、docs/development.md。
// 禁止事项：不要依赖测试执行顺序或手改数据库种子；夹具须在 t.Cleanup 清理。
// 相关文档：docs/superpowers/specs/2027-01-01-clavis-design.md §6.4。
package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/chang110/clavis/internal/model"
)

// TestAcceptanceReadonlyRole 验证只读角色用户的完整验收链路：
// 只能看到被授予的菜单与权限码，读取接口成功，写接口与未授权接口返回 403。
func TestAcceptanceReadonlyRole(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	// 定位 System / SystemUser 菜单（种子保证存在）。
	var menus []*entityMenuRow
	if err := g.DB().Model("cl_menu").Fields("id,name").WhereIn("name", []string{"System", "SystemUser", "SystemUserList"}).Scan(&menus); err != nil {
		t.Fatalf("query seed menus: %v", err)
	}
	menuIDs := map[string]int64{}
	for _, row := range menus {
		menuIDs[row.Name] = row.Id
	}
	if menuIDs["System"] == 0 || menuIDs["SystemUser"] == 0 || menuIDs["SystemUserList"] == 0 {
		t.Fatalf("seed menus missing: %+v", menuIDs)
	}

	// 夹具：确保 GET /api/v1/system/users 已登记为 API；若本次创建则清理。
	var apiID int64
	existingAPI, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/system/users").Value("id")
	if err != nil {
		t.Fatalf("query users list api: %v", err)
	}
	createdAPI := false
	if existingAPI.IsEmpty() {
		apiID, err = g.DB().Model("cl_api").Data(g.Map{
			"name": "用户列表", "method": http.MethodGet, "path": "/api/v1/system/users", "group": "system",
		}).InsertAndGetId()
		if err != nil {
			t.Fatalf("insert users list api fixture: %v", err)
		}
		createdAPI = true
	} else {
		apiID = existingAPI.Int64()
	}
	t.Cleanup(func() {
		if createdAPI {
			_, _ = g.DB().Model("cl_role_api").Where("api_id", apiID).Delete()
			_, _ = g.DB().Model("cl_api").Where("id", apiID).Delete()
		}
	})

	suffix := time.Now().UnixNano() % 1_000_000_000
	roleCode := fmt.Sprintf("acc_ro_%d", suffix)
	username := fmt.Sprintf("acc_%d", suffix)
	deniedUsername := fmt.Sprintf("acc_deny_%d", suffix)
	var roleID, userID int64
	t.Cleanup(func() {
		if userID != 0 {
			status, _, body := doRouterRequest(t, http.MethodDelete,
				fmt.Sprintf("%s/api/v1/system/users/%d", base, userID), "", adminHeader)
			if status != http.StatusOK {
				t.Logf("cleanup delete user failed: status=%d body=%s", status, string(body))
			}
		}
		if roleID != 0 {
			status, _, body := doRouterRequest(t, http.MethodDelete,
				fmt.Sprintf("%s/api/v1/system/roles/%d", base, roleID), "", adminHeader)
			if status != http.StatusOK {
				t.Logf("cleanup delete role failed: status=%d body=%s", status, string(body))
			}
		}
	})

	// 管理员创建只读角色并绑定用户管理菜单与用户列表 API。
	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/roles", map[string]any{
		"code": roleCode, "name": "验收只读角色", "sort": 99, "status": 1, "remark": "stage5 acceptance",
	}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("create role: status=%d res=%+v data=%s", status, res, res.Data)
	}
	roleID = decodeRoleItem(t, res.Data).Id

	status, _, res = doSystemRequest(t, http.MethodPut,
		fmt.Sprintf("%s/api/v1/system/roles/%d/menus", base, roleID),
		map[string]any{"menuIds": []int64{menuIDs["System"], menuIDs["SystemUser"], menuIDs["SystemUserList"]}}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("assign role menus: status=%d res=%+v data=%s", status, res, res.Data)
	}
	status, _, res = doSystemRequest(t, http.MethodPut,
		fmt.Sprintf("%s/api/v1/system/roles/%d/apis", base, roleID),
		map[string]any{"apiIds": []int64{apiID}}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("assign role apis: status=%d res=%+v data=%s", status, res, res.Data)
	}

	// 创建只读角色用户并通过真实登录获取令牌。
	status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
		"username": username, "password": "Accept@123456", "nickname": "验收只读用户", "status": 1,
		"roleIds": []int64{roleID},
	}, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("create readonly user: status=%d res=%+v data=%s", status, res, res.Data)
	}
	userID = decodeUserItem(t, res.Data).Id

	userAccess, _ := mustLogin(t, base, username, "Accept@123456")
	userHeader := authHeader(userAccess)

	// 只读角色没有 Dashboard 菜单，首页路径应指向首个可访问菜单，而不是固定的 /dashboard/index。
	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/user/info", nil, userHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("readonly user/info: status=%d res=%+v data=%s", status, res, res.Data)
	}
	var readonlyInfo model.UserInfo
	if err := json.Unmarshal(res.Data, &readonlyInfo); err != nil {
		t.Fatalf("decode readonly user/info: %v data=%s", err, res.Data)
	}
	if readonlyInfo.HomePath != "/system/user" {
		t.Fatalf("readonly homePath = %q, want /system/user", readonlyInfo.HomePath)
	}

	// 权限码只包含用户列表查看权限。
	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/auth/codes", nil, userHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("readonly auth codes: status=%d res=%+v data=%s", status, res, res.Data)
	}
	var codes []string
	if err := json.Unmarshal(res.Data, &codes); err != nil {
		t.Fatalf("decode auth codes: %v data=%s", err, res.Data)
	}
	sort.Strings(codes)
	if len(codes) != 1 || codes[0] != "system:user:list" {
		t.Fatalf("readonly codes = %v, want [system:user:list]", codes)
	}

	// 菜单树只包含 System → SystemUser，且不包含 button。
	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/menu/all", nil, userHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("readonly menu/all: status=%d res=%+v data=%s", status, res, res.Data)
	}
	var menuTree []*model.RouterRecord
	if err := json.Unmarshal(res.Data, &menuTree); err != nil {
		t.Fatalf("decode menu/all: %v data=%s", err, res.Data)
	}
	if len(menuTree) != 1 || menuTree[0].Name != "System" || menuTree[0].Path != "/system" {
		t.Fatalf("readonly top menu = %+v, want single System", menuTree)
	}
	if len(menuTree[0].Children) != 1 {
		t.Fatalf("readonly system children = %+v, want single SystemUser", menuTree[0].Children)
	}
	child := menuTree[0].Children[0]
	if child.Name != "SystemUser" || child.Path != "user" || child.Component != "/system/user/index" {
		t.Fatalf("readonly child menu = %+v, want SystemUser /system/user/index", child)
	}
	for _, node := range []*model.RouterRecord{menuTree[0], child} {
		if strings.EqualFold(node.Name, "button") {
			t.Fatalf("unexpected button node in menu tree: %+v", node)
		}
	}

	// 已授权的用户列表接口可访问，响应不包含密码字段。
	status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users?page=1&pageSize=10", nil, userHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("readonly list users: status=%d res=%+v data=%s", status, res, res.Data)
	}
	var userList model.UserListResult
	if err := json.Unmarshal(res.Data, &userList); err != nil {
		t.Fatalf("decode readonly users: %v data=%s", err, res.Data)
	}
	if userList.Total < 2 {
		t.Fatalf("readonly users total = %d, want at least admin and readonly user", userList.Total)
	}
	if strings.Contains(strings.ToLower(string(res.Data)), "password") {
		t.Fatalf("user list leaked password field: %s", res.Data)
	}

	// 写接口与未授权接口被拒绝为 403/40300，并返回中文提示。
	deniedCases := []struct {
		name    string
		method  string
		path    string
		payload any
	}{
		{"create user", http.MethodPost, "/api/v1/system/users", map[string]any{
			"username": deniedUsername, "password": "Deny@123456", "nickname": "越权创建", "status": 1,
		}},
		{"list roles", http.MethodGet, "/api/v1/system/roles", nil},
	}
	for _, tc := range deniedCases {
		status, _, res := doSystemRequest(t, tc.method, base+tc.path, tc.payload, userHeader)
		if status != http.StatusForbidden || res.Code != 40300 {
			t.Fatalf("%s: status=%d res=%+v data=%s, want 403/40300", tc.name, status, res, res.Data)
		}
		hasChineseMessage(t, res.Message)
		if string(res.Data) != "null" {
			t.Fatalf("%s: error data = %s, want null", tc.name, res.Data)
		}
	}

	// 确认越权创建没有落库（管理员按用户名查询为空）。
	status, _, res = doSystemRequest(t, http.MethodGet,
		base+"/api/v1/system/users?page=1&pageSize=10&keyword="+url.QueryEscape(deniedUsername),
		nil, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("verify denied user absent: status=%d res=%+v data=%s", status, res, res.Data)
	}
	var checkList model.UserListResult
	if err := json.Unmarshal(res.Data, &checkList); err != nil {
		t.Fatalf("decode denied check: %v data=%s", err, res.Data)
	}
	if checkList.Total != 0 {
		t.Fatalf("denied user was created: total=%d", checkList.Total)
	}
}

type entityMenuRow struct {
	Id   int64
	Name string
}
