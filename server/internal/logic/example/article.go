// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：示例文章业务逻辑（列表过滤分页、详情、创建、更新、软删除）与文章 DTO 映射。
//   - 该改哪里：文章字段/校验/排序规则变更改本文件并同步 api/example/v1/article.go、internal/model/article.go 与 docs/extension.md；
//     service 接口由 gf gen service 生成，controller 由 gf gen ctrl -m 生成。
//   - 禁止事项：不要在控制器写业务/SQL；不要绕过 GoFrame ORM 写方言 SQL；
//     删除必须写 deleted_at 软删除，查询/更新/删除都要排除已软删除文章；文章状态只能为 0 或 1。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package example

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "github.com/chang110/clavis/api/example/v1"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/model/entity"
	"github.com/chang110/clavis/internal/service"
)

type sArticle struct{}

var articleService = &sArticle{}

// New 返回文章逻辑实例；service.RegisterArticle 在 init 中注册。
func New() *sArticle {
	return articleService
}

func init() {
	service.RegisterArticle(New())
}

// List 分页查询未删除文章，支持标题关键字、分类与状态过滤；按 id 倒序。
func (s *sArticle) List(ctx context.Context, req *v1.ArticleListReq) (res *v1.ArticleListRes, err error) {
	page, pageSize := model.NormalizePage(req.Page, req.PageSize)
	m := g.DB().Model("cl_example_article").Ctx(ctx).WhereNull("deleted_at")
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		m = m.Where("title LIKE ?", "%"+keyword+"%")
	}
	if category := strings.TrimSpace(req.Category); category != "" {
		m = m.Where("category", category)
	}
	if req.Status != nil {
		m = m.Where("status", *req.Status)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	rows, err := m.Order("id DESC").Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	list := make([]*model.ArticleItem, 0, len(rows))
	for _, row := range rows {
		var e entity.ClExampleArticle
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		list = append(list, toArticleItem(e))
	}
	result := model.ArticleListResult{List: list, Total: total, Page: page, PageSize: pageSize}
	return &result, nil
}

// Get 查询单篇未删除文章；不存在返回 40400。
func (s *sArticle) Get(ctx context.Context, req *v1.ArticleGetReq) (res *v1.ArticleGetRes, err error) {
	return s.getItem(ctx, req.Id)
}

// Create 创建文章；标题必填且非空白，status 缺省为 1，只能为 0/1。
func (s *sArticle) Create(ctx context.Context, req *v1.ArticleCreateReq) (res *v1.ArticleCreateRes, err error) {
	title, err := normalizeRequired(req.Title, "请输入文章标题")
	if err != nil {
		return nil, err
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	now := gtime.Now()
	result, err := g.DB().Model("cl_example_article").Ctx(ctx).Data(g.Map{
		"title":      title,
		"category":   strings.TrimSpace(req.Category),
		"status":     status,
		"author":     strings.TrimSpace(req.Author),
		"content":    strings.TrimSpace(req.Content),
		"created_at": now,
		"updated_at": now,
	}).Insert()
	if err != nil {
		return nil, err
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.getItem(ctx, newID)
}

// Update 更新未删除文章；标题必填非空白，status 必填且为 0/1；不存在或已删除返回 40400。
func (s *sArticle) Update(ctx context.Context, req *v1.ArticleUpdateReq) (res *v1.ArticleUpdateRes, err error) {
	if _, err := s.getEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	title, err := normalizeRequired(req.Title, "请输入文章标题")
	if err != nil {
		return nil, err
	}
	if req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	if _, err := g.DB().Model("cl_example_article").Ctx(ctx).Data(g.Map{
		"title":      title,
		"category":   strings.TrimSpace(req.Category),
		"status":     *req.Status,
		"author":     strings.TrimSpace(req.Author),
		"content":    strings.TrimSpace(req.Content),
		"updated_at": gtime.Now(),
	}).Where("id", req.Id).WhereNull("deleted_at").Update(); err != nil {
		return nil, err
	}
	return s.getItem(ctx, req.Id)
}

// Delete 软删除文章（写入 deleted_at）；不存在或已删除返回 40400。
func (s *sArticle) Delete(ctx context.Context, req *v1.ArticleDeleteReq) (res *v1.ArticleDeleteRes, err error) {
	if _, err := s.getEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	now := gtime.Now()
	if _, err := g.DB().Model("cl_example_article").Ctx(ctx).Data(g.Map{
		"deleted_at": now,
		"updated_at": now,
	}).Where("id", req.Id).WhereNull("deleted_at").Update(); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

func normalizeRequired(raw, message string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, message)
	}
	return value, nil
}

func (s *sArticle) getEntity(ctx context.Context, id int64) (*entity.ClExampleArticle, error) {
	record, err := g.DB().Model("cl_example_article").Ctx(ctx).Where("id", id).WhereNull("deleted_at").One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "文章不存在")
	}
	var e entity.ClExampleArticle
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sArticle) getItem(ctx context.Context, id int64) (*model.ArticleItem, error) {
	e, err := s.getEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return toArticleItem(*e), nil
}

func toArticleItem(e entity.ClExampleArticle) *model.ArticleItem {
	return &model.ArticleItem{
		Id:        int64(e.Id),
		Title:     e.Title,
		Category:  e.Category,
		Status:    e.Status,
		Author:    e.Author,
		Content:   e.Content,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
