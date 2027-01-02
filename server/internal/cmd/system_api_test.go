package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"

	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/pkg/jwt"
)

func decodeApiItem(t *testing.T, data json.RawMessage) model.ApiItem {
	t.Helper()
	var item model.ApiItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode api item %s: %v", data, err)
	}
	return item
}

func decodeApiList(t *testing.T, data json.RawMessage) model.ApiListResult {
	t.Helper()
	var result model.ApiListResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode api list %s: %v", data, err)
	}
	return result
}

func decodeApiSync(t *testing.T, data json.RawMessage) model.ApiSyncResult {
	t.Helper()
	var result model.ApiSyncResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode api sync %s: %v", data, err)
	}
	return result
}

func listApis(t *testing.T, base string, header map[string]string, query string) model.ApiListResult {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/apis"+query, nil, header)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("list apis%s: status=%d res=%+v data=%s", query, status, res, res.Data)
	}
	return decodeApiList(t, res.Data)
}

type apiRouteKey struct {
	method string
	path   string
}

func currentBusinessRoutes() []apiRouteKey {
	return []apiRouteKey{
		{http.MethodPost, "/api/v1/auth/login"},
		{http.MethodPost, "/api/v1/auth/refresh"},
		{http.MethodPost, "/api/v1/auth/logout"},
		{http.MethodGet, "/api/v1/auth/codes"},
		{http.MethodGet, "/api/v1/user/info"},
		{http.MethodPut, "/api/v1/user/profile"},
		{http.MethodPut, "/api/v1/user/password"},
		{http.MethodGet, "/api/v1/menu/all"},
		{http.MethodGet, "/api/v1/system/users"},
		{http.MethodPost, "/api/v1/system/users"},
		{http.MethodGet, "/api/v1/system/users/{id}"},
		{http.MethodPut, "/api/v1/system/users/{id}"},
		{http.MethodDelete, "/api/v1/system/users/{id}"},
		{http.MethodPut, "/api/v1/system/users/{id}/password"},
		{http.MethodPut, "/api/v1/system/users/{id}/status"},
		{http.MethodGet, "/api/v1/system/roles"},
		{http.MethodPost, "/api/v1/system/roles"},
		{http.MethodGet, "/api/v1/system/roles/{id}"},
		{http.MethodPut, "/api/v1/system/roles/{id}"},
		{http.MethodDelete, "/api/v1/system/roles/{id}"},
		{http.MethodGet, "/api/v1/system/roles/{id}/menus"},
		{http.MethodPut, "/api/v1/system/roles/{id}/menus"},
		{http.MethodGet, "/api/v1/system/roles/{id}/apis"},
		{http.MethodPut, "/api/v1/system/roles/{id}/apis"},
		{http.MethodGet, "/api/v1/system/menus"},
		{http.MethodPost, "/api/v1/system/menus"},
		{http.MethodGet, "/api/v1/system/menus/{id}"},
		{http.MethodPut, "/api/v1/system/menus/{id}"},
		{http.MethodDelete, "/api/v1/system/menus/{id}"},
		{http.MethodGet, "/api/v1/system/apis"},
		{http.MethodPost, "/api/v1/system/apis"},
		{http.MethodPut, "/api/v1/system/apis/{id}"},
		{http.MethodDelete, "/api/v1/system/apis/{id}"},
		{http.MethodPost, "/api/v1/system/apis/sync"},
		{http.MethodGet, "/api/v1/system/dict-types"},
		{http.MethodPost, "/api/v1/system/dict-types"},
		{http.MethodPut, "/api/v1/system/dict-types/{id}"},
		{http.MethodDelete, "/api/v1/system/dict-types/{id}"},
		{http.MethodGet, "/api/v1/system/dict-data"},
		{http.MethodPost, "/api/v1/system/dict-data"},
		{http.MethodPut, "/api/v1/system/dict-data/{id}"},
		{http.MethodDelete, "/api/v1/system/dict-data/{id}"},
		{http.MethodGet, "/api/v1/system/dicts/{typeCode}"},
		{http.MethodGet, "/api/v1/system/stats"},
		{http.MethodGet, "/api/v1/example/articles"},
		{http.MethodPost, "/api/v1/example/articles"},
		{http.MethodGet, "/api/v1/example/articles/{id}"},
		{http.MethodPut, "/api/v1/example/articles/{id}"},
		{http.MethodDelete, "/api/v1/example/articles/{id}"},
	}
}

func apiBindings(t *testing.T, roleID int64) map[apiRouteKey]bool {
	t.Helper()
	rows, err := g.DB().Model("cl_role_api ra").
		LeftJoin("cl_api a", "a.id = ra.api_id").
		Fields("a.method", "a.path").
		Where("ra.role_id", roleID).
		All()
	if err != nil {
		t.Fatalf("query role api bindings: %v", err)
	}
	result := make(map[apiRouteKey]bool, len(rows))
	for _, row := range rows {
		result[apiRouteKey{row["method"].String(), row["path"].String()}] = true
	}
	return result
}

func newSyncTestServer(t *testing.T) *ghttp.Server {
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
	tokens, err := jwt.New(cfg.JWT.Secret, 15*time.Minute, time.Hour, jwt.NewMemoryBlacklist())
	if err != nil {
		t.Fatal(err)
	}
	registerRoutesWith(s, cfg, tokens, nil)
	s.Start()
	t.Cleanup(func() { s.Shutdown() })
	waitListening(t, addr)
	return s
}

func TestSystemApi(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)
	ctx := context.Background()

	t.Run("sync registers real business routes and is idempotent", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis/sync", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("first sync: status=%d res=%+v data=%s", status, res, res.Data)
		}
		first := decodeApiSync(t, res.Data)
		if first.Added <= 0 {
			t.Fatalf("first sync added = %d, want > 0", first.Added)
		}
		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis/sync", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("second sync: status=%d res=%+v data=%s", status, res, res.Data)
		}
		second := decodeApiSync(t, res.Data)
		if second.Added != 0 {
			t.Fatalf("second sync added = %d, want 0", second.Added)
		}

		list := listApis(t, base, adminHeader, "?page=1&pageSize=200")
		if list.Total < len(currentBusinessRoutes()) || len(list.List) < len(currentBusinessRoutes()) {
			t.Fatalf("synced api total = %d, want at least %d", list.Total, len(currentBusinessRoutes()))
		}
		byKey := map[apiRouteKey]*model.ApiItem{}
		for _, item := range list.List {
			key := apiRouteKey{item.Method, item.Path}
			if _, exists := byKey[key]; exists {
				t.Fatalf("duplicate synced api %+v", key)
			}
			byKey[key] = item
			if item.Name == "" || item.Group == "" {
				t.Fatalf("synced api missing name/group: %+v", item)
			}
			if item.Method != http.MethodGet && item.Method != http.MethodPost && item.Method != http.MethodPut &&
				item.Method != http.MethodDelete && item.Method != http.MethodPatch {
				t.Fatalf("synced api has unexpected method: %+v", item)
			}
			if len(item.Path) < len("/api/v1/") || item.Path[:len("/api/v1/")] != "/api/v1/" {
				t.Fatalf("synced api path outside /api/v1/: %+v", item)
			}
			if item.Path == "/api/v1/unknown" || item.Path == "/api/v1/*" || item.Path == "/api.json" || item.Path == "/swagger" {
				t.Fatalf("sync included non-business route: %+v", item)
			}
		}
		for _, want := range currentBusinessRoutes() {
			if byKey[want] == nil {
				t.Fatalf("sync missing route %s %s", want.method, want.path)
			}
		}
		if byKey[apiRouteKey{http.MethodGet, "/api/v1/auth/codes"}].Group != "auth" ||
			byKey[apiRouteKey{http.MethodGet, "/api/v1/system/users"}].Group != "system" {
			t.Fatalf("unexpected group mapping: auth=%q system=%q",
				byKey[apiRouteKey{http.MethodGet, "/api/v1/auth/codes"}].Group,
				byKey[apiRouteKey{http.MethodGet, "/api/v1/system/users"}].Group)
		}
		for _, row := range list.List {
			if row.Path == "/api/v1/auth/login" && row.Method == http.MethodPost {
				if row.Name == "" {
					t.Fatal("login api name is empty")
				}
			}
		}
	})

	t.Run("list filters paging and create update delete validation", func(t *testing.T) {
		customPath := "/api/v1/probe/task7-custom"
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis", map[string]any{
			"name": "Task7 自定义接口", "method": "get", "path": customPath, "remark": "manual api",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create api: status=%d res=%+v data=%s", status, res, res.Data)
		}
		created := decodeApiItem(t, res.Data)
		if created.Id <= 0 || created.Method != http.MethodGet || created.Path != customPath || created.Group != "probe" || created.Name != "Task7 自定义接口" {
			t.Fatalf("created api unexpected: %+v", created)
		}

		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis", map[string]any{
			"name": "重复接口", "method": http.MethodGet, "path": customPath,
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("duplicate api: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		invalidCases := []map[string]any{
			{"name": "非法方法", "method": "TRACE", "path": "/api/v1/probe/task7-bad-method"},
			{"name": "非法方法2", "method": "custom", "path": "/api/v1/probe/task7-bad-method2"},
			{"name": "非法路径", "method": http.MethodGet, "path": "/probe/task7-bad-path"},
			{"name": "非法路径2", "method": http.MethodGet, "path": "/api/v1"},
			{"name": "", "method": http.MethodGet, "path": "/api/v1/probe/task7-empty-name"},
			{"method": http.MethodGet, "path": "/api/v1/probe/task7-missing-name"},
		}
		for _, payload := range invalidCases {
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis", payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("invalid create %+v: status=%d res=%+v", payload, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		list := listApis(t, base, adminHeader, "?page=1&pageSize=1")
		if len(list.List) != 1 || list.Page != 1 || list.PageSize != 1 || list.Total < 1 || list.List[0].Id != created.Id {
			t.Fatalf("list paging wrong: %+v", list)
		}
		byName := listApis(t, base, adminHeader, "?page=1&pageSize=100&keyword=Task7")
		if len(byName.List) != 1 || byName.List[0].Id != created.Id {
			t.Fatalf("keyword name filter wrong: %+v", byName)
		}
		byPath := listApis(t, base, adminHeader, "?page=1&pageSize=100&keyword=task7-custom")
		if len(byPath.List) != 1 || byPath.List[0].Id != created.Id {
			t.Fatalf("keyword path filter wrong: %+v", byPath)
		}
		byMethodGroup := listApis(t, base, adminHeader, "?page=1&pageSize=100&method=get&group=probe")
		if len(byMethodGroup.List) != 1 || byMethodGroup.List[0].Id != created.Id {
			t.Fatalf("method/group filter wrong: %+v", byMethodGroup)
		}
		byGroup := listApis(t, base, adminHeader, "?page=1&pageSize=200&group=system")
		if len(byGroup.List) == 0 {
			t.Fatal("group=system returned no rows")
		}
		for _, item := range byGroup.List {
			if item.Group != "system" {
				t.Fatalf("group filter returned %+v", item)
			}
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/apis/%d", base, created.Id), map[string]any{
			"name": "Task7 更新接口", "method": "patch", "path": customPath, "group": "probe2", "remark": "updated",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update api: status=%d res=%+v data=%s", status, res, res.Data)
		}
		updated := decodeApiItem(t, res.Data)
		if updated.Name != "Task7 更新接口" || updated.Method != http.MethodPatch || updated.Group != "probe2" || updated.Remark != "updated" {
			t.Fatalf("updated api unexpected: %+v", updated)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/apis/%d", base, created.Id), map[string]any{
			"name": "Task7 重复", "method": http.MethodGet, "path": "/api/v1/user/info",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 10000 {
			t.Fatalf("duplicate update api: status=%d res=%+v", status, res)
		}
		hasChineseMessage(t, res.Message)

		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			status, _, res := doSystemRequest(t, method, base+"/api/v1/system/apis/99999999", map[string]any{
				"name": "missing", "method": http.MethodGet, "path": "/api/v1/probe/missing",
			}, adminHeader)
			if status != http.StatusNotFound || res.Code != 40400 {
				t.Fatalf("%s missing api: status=%d res=%+v", method, status, res)
			}
		}

		adminRoleID := roleIDByCode(t, "admin")
		if _, err := g.DB().Model("cl_role_api").Data(g.Map{"role_id": adminRoleID, "api_id": created.Id}).Insert(); err != nil {
			t.Fatalf("insert role api binding: %v", err)
		}
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/apis/%d", base, created.Id), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 || string(res.Data) != "{}" {
			t.Fatalf("delete api: status=%d res=%+v data=%s", status, res, res.Data)
		}
		bound, err := g.DB().Model("cl_role_api").Where("api_id", created.Id).Count()
		if err != nil || bound != 0 {
			t.Fatalf("role api binding not cleaned: count=%d err=%v", bound, err)
		}
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/apis/%d", base, created.Id), nil, adminHeader)
		if status != http.StatusNotFound || res.Code != 40400 {
			t.Fatalf("delete missing api: status=%d res=%+v", status, res)
		}
	})

	t.Run("manual api records survive sync", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis", map[string]any{
			"name": "手动保留接口", "method": http.MethodPost, "path": "/api/v1/probe/manual-keep", "group": "probe",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create manual api: status=%d res=%+v", status, res)
		}
		manual := decodeApiItem(t, res.Data)
		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis/sync", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("sync after manual api: status=%d res=%+v", status, res)
		}
		if syncRes := decodeApiSync(t, res.Data); syncRes.Added != 0 {
			t.Fatalf("sync after manual api added = %d, want 0", syncRes.Added)
		}
		list := listApis(t, base, adminHeader, "?page=1&pageSize=100&keyword=manual-keep")
		if len(list.List) != 1 || list.List[0].Id != manual.Id {
			t.Fatalf("manual api was removed by sync: %+v", list)
		}
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/apis/%d", base, manual.Id), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete manual api: status=%d res=%+v", status, res)
		}
	})

	t.Run("default role api bindings", func(t *testing.T) {
		adminRoleID := roleIDByCode(t, "admin")
		userRoleID := roleIDByCode(t, "user")
		totalApis, err := g.DB().Model("cl_api").Count()
		if err != nil {
			t.Fatalf("count apis: %v", err)
		}
		adminCount, err := g.DB().Model("cl_role_api").Where("role_id", adminRoleID).Count()
		if err != nil || adminCount != totalApis {
			t.Fatalf("admin role api bindings = %d, want %d (err=%v)", adminCount, totalApis, err)
		}
		wantUser := map[apiRouteKey]bool{
			{http.MethodGet, "/api/v1/auth/codes"}:              true,
			{http.MethodPost, "/api/v1/auth/logout"}:            true,
			{http.MethodGet, "/api/v1/user/info"}:               true,
			{http.MethodGet, "/api/v1/menu/all"}:                true,
			{http.MethodGet, "/api/v1/system/stats"}:            true,
			{http.MethodGet, "/api/v1/system/dicts/{typeCode}"}: true,
			{http.MethodGet, "/api/v1/example/articles"}:        true,
			{http.MethodGet, "/api/v1/example/articles/{id}"}:   true,
		}
		gotUser := apiBindings(t, userRoleID)
		if len(gotUser) != len(wantUser) {
			t.Fatalf("user role api bindings = %v, want %v", gotUser, wantUser)
		}
		for key := range wantUser {
			if !gotUser[key] {
				t.Fatalf("user role missing api binding %+v (got %v)", key, gotUser)
			}
		}
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis/sync", nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("idempotent sync: status=%d res=%+v", status, res)
		}
		if syncRes := decodeApiSync(t, res.Data); syncRes.Added != 0 {
			t.Fatalf("idempotent sync added = %d, want 0", syncRes.Added)
		}
		if again := apiBindings(t, userRoleID); len(again) != len(wantUser) {
			t.Fatalf("user role api bindings after repeat = %v", again)
		}
	})

	t.Run("permission enforcement by default bindings and live rebinding", func(t *testing.T) {
		adminUser := mustCreateUser(t, base, adminAccess, fmt.Sprintf("task7_admin_%d", time.Now().UnixNano()), "secret123", []int64{roleIDByCode(t, "admin")})
		userUser := mustCreateUser(t, base, adminAccess, fmt.Sprintf("task7_user_%d", time.Now().UnixNano()), "secret123", []int64{roleIDByCode(t, "user")})
		defer func() {
			for _, id := range []int64{adminUser.Id, userUser.Id} {
				doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, id), nil, adminHeader)
			}
		}()

		adminAccess2, _ := mustLogin(t, base, adminUser.Username, "secret123")
		userAccess, _ := mustLogin(t, base, userUser.Username, "secret123")
		admin2Header := authHeader(adminAccess2)
		userHeader := authHeader(userAccess)

		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, admin2Header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("admin-role user list users: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/users", map[string]any{
			"username": fmt.Sprintf("t7w_%d", time.Now().UnixNano()%1000000000),
			"password": "secret123", "nickname": "管理员写入",
		}, admin2Header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("admin-role user create user: status=%d res=%+v data=%s", status, res, res.Data)
		}
		createdByAdmin := decodeUserItem(t, res.Data)
		defer doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, createdByAdmin.Id), nil, adminHeader)

		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, userHeader)
		if status != http.StatusForbidden || res.Code != 40300 {
			t.Fatalf("user-role user list users: status=%d res=%+v", status, res)
		}
		articleID, err := g.DB().Model("cl_example_article").WhereNull("deleted_at").Value("id")
		if err != nil || articleID.Int64() == 0 {
			t.Fatalf("query example article: id=%v err=%v", articleID, err)
		}
		for _, path := range []string{"/api/v1/auth/codes", "/api/v1/user/info", "/api/v1/menu/all", "/api/v1/example/articles", fmt.Sprintf("/api/v1/example/articles/%d", articleID.Int64())} {
			status, _, res := doSystemRequest(t, http.MethodGet, base+path, nil, userHeader)
			if status != http.StatusOK || res.Code != 0 {
				t.Fatalf("user-role login-only GET %s: status=%d res=%+v", path, status, res)
			}
		}
		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/example/articles", map[string]any{"title": "用户不应创建"}, userHeader)
		if status != http.StatusForbidden || res.Code != 40300 {
			t.Fatalf("user-role create article should be forbidden: status=%d res=%+v", status, res)
		}
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, nil)
		if status != http.StatusUnauthorized || res.Code != 40100 {
			t.Fatalf("missing token: status=%d res=%+v", status, res)
		}

		apiID, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/system/users").Value("id")
		if err != nil || apiID.Int64() == 0 {
			t.Fatalf("query system users api: id=%v err=%v", apiID, err)
		}
		if _, err := g.DB().Model("cl_role_api").Data(g.Map{"role_id": roleIDByCode(t, "user"), "api_id": apiID.Int64()}).Insert(); err != nil {
			t.Fatalf("bind user api: %v", err)
		}
		defer g.DB().Model("cl_role_api").Where("role_id", roleIDByCode(t, "user")).Where("api_id", apiID.Int64()).Delete()
		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/system/users", nil, userHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("user after binding list permission: status=%d res=%+v", status, res)
		}
	})

	t.Run("startup sync respects syncApiOnStart", func(t *testing.T) {
		routeID, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/system/apis").Value("id")
		if err != nil || routeID.Int64() == 0 {
			t.Fatalf("query system apis route: id=%v err=%v", routeID, err)
		}
		id := routeID.Int64()
		if _, err := g.DB().Model("cl_role_api").Where("api_id", id).Delete(); err != nil {
			t.Fatalf("delete route bindings: %v", err)
		}
		if _, err := g.DB().Model("cl_api").Where("id", id).Delete(); err != nil {
			t.Fatalf("delete route record: %v", err)
		}
		s := newSyncTestServer(t)
		cfg := testServerConfig()
		cfg.App.SyncApiOnStart = false
		if err := syncAPIsOnStart(ctx, s, cfg); err != nil {
			t.Fatalf("sync disabled: %v", err)
		}
		count, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/system/apis").Count()
		if err != nil || count != 0 {
			t.Fatalf("syncApiOnStart=false should not add route: count=%d err=%v", count, err)
		}
		cfg.App.SyncApiOnStart = true
		if err := syncAPIsOnStart(ctx, s, cfg); err != nil {
			t.Fatalf("sync enabled: %v", err)
		}
		count, err = g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", "/api/v1/system/apis").Count()
		if err != nil || count != 1 {
			t.Fatalf("syncApiOnStart=true should add route: count=%d err=%v", count, err)
		}
		if !apiBindings(t, roleIDByCode(t, "admin"))[apiRouteKey{http.MethodGet, "/api/v1/system/apis"}] {
			t.Fatal("admin role binding not restored after startup sync")
		}
	})
}
