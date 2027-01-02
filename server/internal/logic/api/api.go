// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：系统 API 管理业务逻辑（分页列表、创建、更新、删除、路由同步）与 DTO 映射。
//   - 该改哪里：API 字段/校验/同步规则变更改本文件并同步 api/system/v1/api.go 与 docs/extension.md；
//     路由扫描过滤在 internal/pkg/routeinfo；默认角色绑定在 bootstrap/seed/seed_system.go 的 EnsureDefaultRoleAPIBindings。
//   - 禁止事项：不要删除手动新增的 cl_api 记录；不要在控制器写业务/SQL；不要绕过 GoFrame ORM 写方言 SQL；
//     生成文件 internal/service、internal/model/entity、internal/model/do 不要手改。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package api

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/bootstrap/seed"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/model/entity"
	"github.com/chang110/clavis/internal/pkg/routeinfo"
	"github.com/chang110/clavis/internal/service"
)

type sApi struct{}

var apiService = &sApi{}

// New 返回接口逻辑实例；service.RegisterApi 在 init 中注册。
func New() *sApi {
	return apiService
}

func init() {
	service.RegisterApi(New())
}

// List 返回接口分页列表，支持 keyword(name/path)、method、group 过滤，按 id 降序。
func (s *sApi) List(ctx context.Context, req *v1.ApiListReq) (res *v1.ApiListRes, err error) {
	page, pageSize := model.NormalizePage(req.Page, req.PageSize)
	m := g.DB().Model("cl_api").Ctx(ctx)
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		m = m.Where("(name LIKE ? OR path LIKE ?)", like, like)
	}
	if method := strings.ToUpper(strings.TrimSpace(req.Method)); method != "" {
		m = m.Where("method", method)
	}
	if group := strings.TrimSpace(req.Group); group != "" {
		m = m.Where("`group` = ?", group)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	rows, err := m.Order("id DESC").Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	items := make([]*model.ApiItem, 0, len(rows))
	for _, row := range rows {
		var e entity.ClApi
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		items = append(items, toApiItem(e))
	}
	return &model.ApiListResult{List: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Create 校验名称/方法/路径与唯一性后创建接口；method 自动转大写，group 缺省取路径首段。
func (s *sApi) Create(ctx context.Context, req *v1.ApiCreateReq) (res *v1.ApiCreateRes, err error) {
	name, err := normalizeAPIName(req.Name)
	if err != nil {
		return nil, err
	}
	method, err := normalizeAPIMethod(req.Method)
	if err != nil {
		return nil, err
	}
	path, err := normalizeAPIPath(req.Path)
	if err != nil {
		return nil, err
	}
	group := normalizeAPIGroup(req.Group, path)
	count, err := g.DB().Model("cl_api").Ctx(ctx).Where("method", method).Where("path", path).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(consts.CodeBusiness, "接口已存在")
	}
	result, err := g.DB().Model("cl_api").Ctx(ctx).Data(g.Map{
		"name":   name,
		"method": method,
		"path":   path,
		"group":  group,
		"remark": req.Remark,
	}).Insert()
	if err != nil {
		return nil, err
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.getApiItem(ctx, newID)
}

// Update 更新接口字段；唯一性校验忽略自身，method/path 规则与创建一致。
func (s *sApi) Update(ctx context.Context, req *v1.ApiUpdateReq) (res *v1.ApiUpdateRes, err error) {
	if _, err := s.getApiEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	name, err := normalizeAPIName(req.Name)
	if err != nil {
		return nil, err
	}
	method, err := normalizeAPIMethod(req.Method)
	if err != nil {
		return nil, err
	}
	path, err := normalizeAPIPath(req.Path)
	if err != nil {
		return nil, err
	}
	group := normalizeAPIGroup(req.Group, path)
	count, err := g.DB().Model("cl_api").Ctx(ctx).
		Where("method", method).
		Where("path", path).
		Where("id <> ?", req.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(consts.CodeBusiness, "接口已存在")
	}
	if _, err := g.DB().Model("cl_api").Ctx(ctx).Data(g.Map{
		"name":       name,
		"method":     method,
		"path":       path,
		"group":      group,
		"remark":     req.Remark,
		"updated_at": gtime.Now(),
	}).Where("id", req.Id).Update(); err != nil {
		return nil, err
	}
	return s.getApiItem(ctx, req.Id)
}

// Delete 删除接口并清理角色 API 绑定；不存在时返回 40400。
func (s *sApi) Delete(ctx context.Context, req *v1.ApiDeleteReq) (res *v1.ApiDeleteRes, err error) {
	if _, err := s.getApiEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("cl_role_api").Ctx(ctx).Where("api_id", req.Id).Delete(); err != nil {
			return err
		}
		_, err := tx.Model("cl_api").Ctx(ctx).Where("id", req.Id).Delete()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// Sync 扫描当前请求所用 server 的已注册路由并补齐 cl_api，随后确保默认角色 API 绑定。
func (s *sApi) Sync(ctx context.Context, req *v1.ApiSyncReq) (res *v1.ApiSyncRes, err error) {
	var server *ghttp.Server
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		server = r.Server
	}
	added, err := syncWithServer(ctx, server)
	if err != nil {
		return nil, err
	}
	return &model.ApiSyncResult{Added: added}, nil
}

// SyncWithServer 使用显式 server 扫描路由并同步 cl_api，供启动阶段（无请求上下文）调用。
func SyncWithServer(ctx context.Context, server *ghttp.Server) (int, error) {
	return syncWithServer(ctx, server)
}

func syncWithServer(ctx context.Context, server *ghttp.Server) (int, error) {
	if server == nil {
		server = g.Server()
	}
	routes := routeinfo.FromServer(server)
	if len(routes) == 0 {
		return 0, gerror.New("未发现可同步的业务路由（/api/v1），请检查路由绑定是否在启动同步前完成")
	}
	added := 0
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, route := range routes {
			count, err := tx.Model("cl_api").Ctx(ctx).
				Where("method", route.Method).
				Where("path", route.Path).
				Count()
			if err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			if _, err := tx.Model("cl_api").Ctx(ctx).Data(g.Map{
				"name":   route.Name,
				"method": route.Method,
				"path":   route.Path,
				"group":  route.Group,
				"remark": "",
			}).Insert(); err != nil {
				return err
			}
			added++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err := seed.EnsureDefaultRoleAPIBindings(ctx); err != nil {
		return 0, err
	}
	return added, nil
}

func (s *sApi) getApiEntity(ctx context.Context, id int64) (*entity.ClApi, error) {
	record, err := g.DB().Model("cl_api").Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "接口不存在")
	}
	var e entity.ClApi
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sApi) getApiItem(ctx context.Context, id int64) (*model.ApiItem, error) {
	e, err := s.getApiEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return toApiItem(*e), nil
}

func normalizeAPIName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, "请输入接口名称")
	}
	return name, nil
}

func normalizeAPIMethod(raw string) (string, error) {
	method := strings.ToUpper(strings.TrimSpace(raw))
	switch method {
	case "GET", "POST", "PUT", "DELETE", "PATCH":
		return method, nil
	default:
		return "", gerror.NewCode(consts.CodeInvalidParam, "请求方法只能为 GET/POST/PUT/DELETE/PATCH")
	}
}

func normalizeAPIPath(raw string) (string, error) {
	path := strings.TrimSpace(raw)
	if path == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, "请输入接口路径")
	}
	if !strings.HasPrefix(path, "/api/v1/") || len(path) <= len("/api/v1/") {
		return "", gerror.NewCode(consts.CodeInvalidParam, "接口路径必须以 /api/v1/ 开头且路径段不能为空")
	}
	return path, nil
}

func normalizeAPIGroup(raw, path string) string {
	group := strings.TrimSpace(raw)
	if group != "" {
		return group
	}
	rest := strings.TrimPrefix(path, "/api/v1/")
	if idx := strings.Index(rest, "/"); idx >= 0 {
		return rest[:idx]
	}
	return rest
}

func toApiItem(e entity.ClApi) *model.ApiItem {
	return &model.ApiItem{
		Id:        int64(e.Id),
		Name:      e.Name,
		Method:    e.Method,
		Path:      e.Path,
		Group:     e.Group,
		Remark:    e.Remark,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
