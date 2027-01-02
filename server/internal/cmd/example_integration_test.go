package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/chang110/clavis/internal/bootstrap/dbinit"
	"github.com/chang110/clavis/internal/bootstrap/seed"
	"github.com/chang110/clavis/internal/model"
)

var exampleSeedArticles = []struct {
	Title    string
	Category string
}{
	{"Clavis 快速上手", "tech"},
	{"权限与菜单配置指南", "product"},
	{"示例文章：记录你的想法", "essay"},
}

func decodeArticleItem(t *testing.T, data json.RawMessage) model.ArticleItem {
	t.Helper()
	var item model.ArticleItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode article item %s: %v", data, err)
	}
	return item
}

func decodeArticleList(t *testing.T, data json.RawMessage) model.ArticleListResult {
	t.Helper()
	var result model.ArticleListResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode article list %s: %v", data, err)
	}
	return result
}

func listArticles(t *testing.T, base string, header map[string]string, query string) model.ArticleListResult {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/example/articles"+query, nil, header)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("list articles%s: status=%d res=%+v data=%s", query, status, res, res.Data)
	}
	return decodeArticleList(t, res.Data)
}

func findArticleByTitle(items []*model.ArticleItem, title string) *model.ArticleItem {
	for _, item := range items {
		if item != nil && item.Title == title {
			return item
		}
	}
	return nil
}

// bindExampleArticleAPIs 为 user 角色登记示例文章 GET 路由并绑定，测试结束后清理夹具。
func bindExampleArticleAPIs(t *testing.T) {
	t.Helper()
	roleID := roleIDByCode(t, "user")
	routes := []struct {
		name string
		path string
	}{
		{"文章列表", "/api/v1/example/articles"},
		{"文章详情", "/api/v1/example/articles/{id}"},
	}
	for _, route := range routes {
		existing, err := g.DB().Model("cl_api").Where("method", http.MethodGet).Where("path", route.path).Value("id")
		if err != nil {
			t.Fatalf("query example api %s: %v", route.path, err)
		}
		var apiID int64
		createdAPI := false
		if existing.IsEmpty() {
			apiID, err = g.DB().Model("cl_api").Data(g.Map{
				"name": route.name, "method": http.MethodGet, "path": route.path, "group": "example",
			}).InsertAndGetId()
			if err != nil {
				t.Fatalf("insert example api %s: %v", route.path, err)
			}
			createdAPI = true
		} else {
			apiID = existing.Int64()
		}
		bound, err := g.DB().Model("cl_role_api").Where("role_id", roleID).Where("api_id", apiID).Count()
		if err != nil {
			t.Fatalf("query example api binding %s: %v", route.path, err)
		}
		createdBind := false
		if bound == 0 {
			if _, err := g.DB().Model("cl_role_api").Data(g.Map{"role_id": roleID, "api_id": apiID}).Insert(); err != nil {
				t.Fatalf("bind example api %s: %v", route.path, err)
			}
			createdBind = true
		}
		apiIDForCleanup := apiID
		routePath := route.path
		t.Cleanup(func() {
			if createdBind {
				_, _ = g.DB().Model("cl_role_api").Where("role_id", roleID).Where("api_id", apiIDForCleanup).Delete()
			}
			if createdAPI {
				_, _ = g.DB().Model("cl_role_api").Where("api_id", apiIDForCleanup).Delete()
				_, _ = g.DB().Model("cl_api").Where("id", apiIDForCleanup).Where("path", routePath).Delete()
			}
		})
	}
}

func TestSeedExample(t *testing.T) {
	ctx := context.Background()
	systemIdx, exampleIdx := -1, -1
	for i, m := range seed.All {
		switch m.Name {
		case "system":
			if m.Seed != nil {
				systemIdx = i
			}
		case "example":
			if m.Seed != nil {
				exampleIdx = i
			}
		}
	}
	if systemIdx < 0 {
		t.Fatal("seed.All 未登记 system 模块")
	}
	if exampleIdx < 0 {
		t.Fatal("seed.All 未登记 example 模块")
	}
	if exampleIdx <= systemIdx {
		t.Fatalf("seed.All 中 example(%d) 应排在 system(%d) 之后", exampleIdx, systemIdx)
	}

	for _, expected := range exampleSeedArticles {
		row, err := g.DB().Model("cl_example_article").Unscoped().Where("title", expected.Title).One()
		if err != nil || row.IsEmpty() {
			t.Fatalf("缺少示例文章 %q: err=%v row=%v", expected.Title, err, row)
		}
		if row["category"].String() != expected.Category {
			t.Fatalf("示例文章 %q 分类 = %q, want %q", expected.Title, row["category"].String(), expected.Category)
		}
		if row["status"].Int() != 1 || row["author"].String() != "Clavis" || strings.TrimSpace(row["content"].String()) == "" {
			t.Fatalf("示例文章 %q 字段不符: %#v", expected.Title, row)
		}
		if row["deleted_at"] != nil && !row["deleted_at"].IsNil() {
			t.Fatalf("示例文章 %q 不应处于软删除状态: deleted_at=%v", expected.Title, row["deleted_at"])
		}
	}

	before, err := g.DB().Model("cl_example_article").Unscoped().Count()
	if err != nil {
		t.Fatalf("count example articles: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := dbinit.Run(ctx); err != nil {
			t.Fatalf("第 %d 次 dbinit.Run 失败: %v", i+1, err)
		}
	}
	after, err := g.DB().Model("cl_example_article").Unscoped().Count()
	if err != nil {
		t.Fatalf("count example articles after dbinit: %v", err)
	}
	if after != before {
		t.Fatalf("重复执行种子后示例文章数量从 %d 变为 %d", before, after)
	}

	// 已软删除的种子文章同样按标题判重，不应重新插入。
	deletedTitle := exampleSeedArticles[0].Title
	if _, err := g.DB().Model("cl_example_article").Where("title", deletedTitle).Data(g.Map{"deleted_at": gtime.Now()}).Update(); err != nil {
		t.Fatalf("soft delete seed article: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("cl_example_article").Unscoped().Where("title", deletedTitle).Data(g.Map{"deleted_at": nil}).Update()
	})
	if err := dbinit.Run(ctx); err != nil {
		t.Fatalf("dbinit after soft deleted seed: %v", err)
	}
	count, err := g.DB().Model("cl_example_article").Unscoped().Where("title", deletedTitle).Count()
	if err != nil || count != 1 {
		t.Fatalf("软删除种子文章后再次初始化应保持 1 条: count=%d err=%v", count, err)
	}
}

func TestExampleArticle(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	createdTitle := fmt.Sprintf("Task9 测试文章 %d", time.Now().UnixNano())
	var createdID, disabledID int64
	t.Cleanup(func() {
		for _, id := range []int64{createdID, disabledID} {
			if id > 0 {
				_, _ = g.DB().Model("cl_example_article").Unscoped().Where("id", id).Delete()
			}
		}
	})

	t.Run("seeded articles list filters and order", func(t *testing.T) {
		all := listArticles(t, base, adminHeader, "?page=1&pageSize=100")
		if all.Page != 1 || all.PageSize != 100 || all.Total < len(exampleSeedArticles) {
			t.Fatalf("unexpected article page metadata: %+v", all)
		}
		for i := 1; i < len(all.List); i++ {
			if all.List[i-1].Id < all.List[i].Id {
				t.Fatalf("articles are not ordered by id desc: %d before %d", all.List[i-1].Id, all.List[i].Id)
			}
		}
		for _, expected := range exampleSeedArticles {
			item := findArticleByTitle(all.List, expected.Title)
			if item == nil {
				t.Fatalf("seed article %q not found in list: %+v", expected.Title, all.List)
			}
			if item.Category != expected.Category || item.Status != 1 || item.Author != "Clavis" || strings.TrimSpace(item.Content) == "" {
				t.Fatalf("seed article %q unexpected: %+v", expected.Title, item)
			}
		}

		byKeyword := listArticles(t, base, adminHeader, "?page=1&pageSize=100&keyword=Clavis")
		if findArticleByTitle(byKeyword.List, exampleSeedArticles[0].Title) == nil {
			t.Fatalf("keyword=Clavis missing seed article: %+v", byKeyword)
		}
		for _, item := range byKeyword.List {
			if !strings.Contains(strings.ToLower(item.Title), "clavis") {
				t.Fatalf("keyword=Clavis returned non-matching title: %+v", item)
			}
		}

		byCategory := listArticles(t, base, adminHeader, "?page=1&pageSize=100&category=product")
		if findArticleByTitle(byCategory.List, exampleSeedArticles[1].Title) == nil {
			t.Fatalf("category=product missing seed article: %+v", byCategory)
		}
		for _, item := range byCategory.List {
			if item.Category != "product" {
				t.Fatalf("category=product returned wrong item: %+v", item)
			}
		}

		disabled := listArticles(t, base, adminHeader, "?page=1&pageSize=100&status=0")
		for _, item := range disabled.List {
			if item.Status != 0 {
				t.Fatalf("status=0 returned enabled item: %+v", item)
			}
			if findArticleByTitle(all.List, item.Title) != nil {
				t.Fatalf("status=0 returned seed article: %+v", item)
			}
		}

		page := listArticles(t, base, adminHeader, "?page=1&pageSize=2")
		if page.Page != 1 || page.PageSize != 2 || len(page.List) != 2 || page.Total < len(exampleSeedArticles) {
			t.Fatalf("article paging unexpected: %+v", page)
		}
		page2 := listArticles(t, base, adminHeader, "?page=2&pageSize=2")
		if page2.Page != 2 || len(page2.List) == 0 {
			t.Fatalf("article second page unexpected: %+v", page2)
		}
		if page.List[1].Id < page2.List[0].Id {
			t.Fatalf("article paging order broken: first page=%+v second page=%+v", page.List, page2.List)
		}

		seedID := findArticleByTitle(all.List, exampleSeedArticles[0].Title).Id
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/example/articles/%d", base, seedID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get seed article: status=%d res=%+v data=%s", status, res, res.Data)
		}
		got := decodeArticleItem(t, res.Data)
		if got.Id != seedID || got.Title != exampleSeedArticles[0].Title {
			t.Fatalf("get seed article unexpected: %+v", got)
		}

		status, _, res = doSystemRequest(t, http.MethodGet, base+"/api/v1/example/articles/99999999", nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
	})

	t.Run("create validation and filters", func(t *testing.T) {
		invalidCases := []struct {
			name    string
			payload map[string]any
		}{
			{"missing title", map[string]any{"category": "tech"}},
			{"blank title", map[string]any{"title": "   "}},
			{"invalid status", map[string]any{"title": "非法状态文章", "status": 2}},
			{"negative status", map[string]any{"title": "非法状态文章", "status": -1}},
		}
		for _, tc := range invalidCases {
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/example/articles", tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/example/articles", map[string]any{
			"title": createdTitle, "category": "tech", "author": "测试员", "content": "正文内容",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create article: status=%d res=%+v data=%s", status, res, res.Data)
		}
		created := decodeArticleItem(t, res.Data)
		if created.Id <= 0 || created.Title != createdTitle || created.Category != "tech" || created.Status != 1 || created.Author != "测试员" || created.Content != "正文内容" {
			t.Fatalf("created article unexpected: %+v", created)
		}
		createdID = created.Id

		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/example/articles", map[string]any{
			"title": createdTitle + " 禁用", "category": "essay", "status": 0, "content": "禁用正文",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create disabled article: status=%d res=%+v data=%s", status, res, res.Data)
		}
		disabled := decodeArticleItem(t, res.Data)
		if disabled.Id <= 0 || disabled.Status != 0 {
			t.Fatalf("created disabled article unexpected: %+v", disabled)
		}
		disabledID = disabled.Id

		byKeyword := listArticles(t, base, adminHeader, "?page=1&pageSize=100&keyword=Task9")
		if findArticleByTitle(byKeyword.List, createdTitle) == nil || findArticleByTitle(byKeyword.List, disabled.Title) == nil {
			t.Fatalf("keyword=Task9 missing created articles: %+v", byKeyword)
		}
		enabled := listArticles(t, base, adminHeader, "?page=1&pageSize=100&keyword=Task9&status=1")
		if findArticleByTitle(enabled.List, createdTitle) == nil || findArticleByTitle(enabled.List, disabled.Title) != nil {
			t.Fatalf("status=1 filter unexpected: %+v", enabled)
		}
		disabledList := listArticles(t, base, adminHeader, "?page=1&pageSize=100&keyword=Task9&status=0")
		if findArticleByTitle(disabledList.List, createdTitle) != nil || findArticleByTitle(disabledList.List, disabled.Title) == nil {
			t.Fatalf("status=0 filter unexpected: %+v", disabledList)
		}
		essay := listArticles(t, base, adminHeader, "?page=1&pageSize=100&category=essay")
		if findArticleByTitle(essay.List, disabled.Title) == nil {
			t.Fatalf("category=essay missing created article: %+v", essay)
		}
	})

	t.Run("detail update and validation", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get created article: status=%d res=%+v data=%s", status, res, res.Data)
		}
		got := decodeArticleItem(t, res.Data)
		if got.Id != createdID || got.Title != createdTitle || got.Status != 1 {
			t.Fatalf("get created article unexpected: %+v", got)
		}

		updatedTitle := createdTitle + " 已更新"
		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), map[string]any{
			"title": updatedTitle, "category": "product", "status": 0, "author": "更新作者", "content": "更新后的内容",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update article: status=%d res=%+v data=%s", status, res, res.Data)
		}
		updated := decodeArticleItem(t, res.Data)
		if updated.Title != updatedTitle || updated.Category != "product" || updated.Status != 0 || updated.Author != "更新作者" || updated.Content != "更新后的内容" {
			t.Fatalf("updated article unexpected: %+v", updated)
		}
		found := listArticles(t, base, adminHeader, "?page=1&pageSize=100&keyword=Task9&status=0")
		if findArticleByTitle(found.List, updatedTitle) == nil {
			t.Fatalf("updated article not in status=0 list: %+v", found)
		}

		invalidCases := []struct {
			name    string
			payload map[string]any
		}{
			{"missing title", map[string]any{"status": 1}},
			{"blank title", map[string]any{"title": "   ", "status": 1}},
			{"missing status", map[string]any{"title": "缺状态"}},
			{"invalid status", map[string]any{"title": "非法状态", "status": 2}},
		}
		for _, tc := range invalidCases {
			status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, base+"/api/v1/example/articles/99999999", map[string]any{
			"title": "不存在", "status": 1,
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
	})

	t.Run("delete soft deletes and updates stats", func(t *testing.T) {
		statsBefore := func() model.Stats {
			t.Helper()
			status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/stats", nil, adminHeader)
			if status != http.StatusOK || res.Code != 0 {
				t.Fatalf("get stats: status=%d res=%+v data=%s", status, res, res.Data)
			}
			return decodeStats(t, res.Data)
		}
		before := statsBefore()
		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete article: status=%d res=%+v data=%s", status, res, res.Data)
		}
		assertEmptyObjectData(t, res.Data)
		if after := statsBefore(); after.ArticleCount != before.ArticleCount-1 {
			t.Fatalf("articleCount after delete = %d, want %d", after.ArticleCount, before.ArticleCount-1)
		}

		status, _, res = doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), map[string]any{
			"title": "更新已删除", "status": 1,
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/example/articles/%d", base, createdID), nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)

		list := listArticles(t, base, adminHeader, "?page=1&pageSize=100&keyword=Task9")
		if item := findArticleByTitle(list.List, createdTitle+" 已更新"); item != nil {
			t.Fatalf("deleted article still listed: %+v", list)
		}
		row, err := g.DB().Model("cl_example_article").Unscoped().Where("id", createdID).One()
		if err != nil || row.IsEmpty() {
			t.Fatalf("soft deleted row missing: err=%v row=%v", err, row)
		}
		if row["deleted_at"].IsNil() {
			t.Fatalf("deleted_at not written for article %d: %#v", createdID, row)
		}
	})

	t.Run("user role can list and view articles", func(t *testing.T) {
		username := fmt.Sprintf("t9_user_%d", time.Now().UnixNano()%1000000000)
		createdUser := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{roleIDByCode(t, "user")})
		t.Cleanup(func() {
			doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, createdUser.Id), nil, adminHeader)
		})
		userAccess, _ := mustLogin(t, base, username, "secret123")
		userHeader := authHeader(userAccess)
		bindExampleArticleAPIs(t)

		list := listArticles(t, base, userHeader, "?page=1&pageSize=10")
		if list.Total < len(exampleSeedArticles) {
			t.Fatalf("user role list articles unexpected: %+v", list)
		}
		item := findArticleByTitle(list.List, exampleSeedArticles[0].Title)
		if item == nil {
			t.Fatalf("user role list missing seed article: %+v", list)
		}
		status, _, res := doSystemRequest(t, http.MethodGet, fmt.Sprintf("%s/api/v1/example/articles/%d", base, item.Id), nil, userHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("user role get article: status=%d res=%+v data=%s", status, res, res.Data)
		}

		for _, path := range []string{"/api/v1/example/articles", fmt.Sprintf("/api/v1/example/articles/%d", item.Id)} {
			status, _, res := doSystemRequest(t, http.MethodGet, base+path, nil, nil)
			assertAPIError(t, status, res, http.StatusUnauthorized, 40100)
		}
	})
}
