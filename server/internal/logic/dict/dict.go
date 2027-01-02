// 文件约定（详见 docs/architecture.md、docs/backend.md 与 docs/extension.md）：
//   - 职责：系统字典业务逻辑（类型与数据 CRUD、类型编码级联、按启用类型读取启用数据）与字典 DTO 映射。
//   - 该改哪里：字典字段/校验/排序规则变更改本文件并同步 api/system/v1/dict.go、internal/model/dict.go 与 docs/extension.md；
//     类型删除级联数据、类型编码变更级联数据必须在事务内完成；service 接口由 gf gen service 生成，
//     controller 由 gf gen ctrl -m 生成。
//   - 禁止事项：不要在控制器写业务/SQL；不要绕过 GoFrame ORM 写方言 SQL；
//     不要把不存在/禁用的字典类型在 /system/dicts/{typeCode} 返回错误，应返回空数组；
//     字典数据唯一性为 (type_code, value)，不要跨类型判重。
//   - 相关文档：docs/extension.md、docs/backend.md、docs/permissions.md、docs/database.md、docs/architecture.md
package dict

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "github.com/chang110/clavis/api/system/v1"
	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
	"github.com/chang110/clavis/internal/model/entity"
	"github.com/chang110/clavis/internal/service"
)

type sDict struct{}

var dictService = &sDict{}

// New 返回字典逻辑实例；service.RegisterDict 在 init 中注册。
func New() *sDict {
	return dictService
}

func init() {
	service.RegisterDict(New())
}

// TypeList 分页查询字典类型，keyword 匹配 code/name，status 过滤；按 id 倒序。
func (s *sDict) TypeList(ctx context.Context, req *v1.DictTypeListReq) (res *v1.DictTypeListRes, err error) {
	page, pageSize := model.NormalizePage(req.Page, req.PageSize)
	m := g.DB().Model("cl_dict_type").Ctx(ctx)
	keyword := strings.TrimSpace(req.Keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		m = m.Where("(code LIKE ? OR name LIKE ?)", like, like)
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
	list := make([]*model.DictTypeItem, 0, len(rows))
	for _, row := range rows {
		var e entity.ClDictType
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		list = append(list, toDictTypeItem(e))
	}
	result := model.DictTypeListResult{List: list, Total: total, Page: page, PageSize: pageSize}
	return &result, nil
}

// TypeCreate 创建字典类型；code/name 必填且非空白，code 唯一，status 缺省为 1。
func (s *sDict) TypeCreate(ctx context.Context, req *v1.DictTypeCreateReq) (res *v1.DictTypeCreateRes, err error) {
	code, err := normalizeRequired(req.Code, "请输入字典类型编码")
	if err != nil {
		return nil, err
	}
	name, err := normalizeRequired(req.Name, "请输入字典类型名称")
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
	if err := s.ensureTypeCodeUnique(ctx, code, 0); err != nil {
		return nil, err
	}
	result, err := g.DB().Model("cl_dict_type").Ctx(ctx).Data(g.Map{
		"code": code, "name": name, "status": status, "remark": strings.TrimSpace(req.Remark),
	}).Insert()
	if err != nil {
		return nil, err
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.getTypeItem(ctx, newID)
}

// TypeUpdate 更新字典类型；code 变更时校验唯一并在事务中级联更新字典数据 type_code；status 必须为 0/1。
func (s *sDict) TypeUpdate(ctx context.Context, req *v1.DictTypeUpdateReq) (res *v1.DictTypeUpdateRes, err error) {
	existing, err := s.getTypeEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	code, err := normalizeRequired(req.Code, "请输入字典类型编码")
	if err != nil {
		return nil, err
	}
	name, err := normalizeRequired(req.Name, "请输入字典类型名称")
	if err != nil {
		return nil, err
	}
	if req.Status == nil {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "请选择状态")
	}
	status := *req.Status
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	if err := s.ensureTypeCodeUnique(ctx, code, req.Id); err != nil {
		return nil, err
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if code != existing.Code {
			if _, err := tx.Model("cl_dict_data").Ctx(ctx).Where("type_code", existing.Code).
				Data(g.Map{"type_code": code, "updated_at": gtime.Now()}).Update(); err != nil {
				return err
			}
		}
		_, err := tx.Model("cl_dict_type").Ctx(ctx).Data(g.Map{
			"code": code, "name": name, "status": status, "remark": strings.TrimSpace(req.Remark),
			"updated_at": gtime.Now(),
		}).Where("id", req.Id).Update()
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.getTypeItem(ctx, req.Id)
}

// TypeDelete 事务删除字典类型及其全部字典数据。
func (s *sDict) TypeDelete(ctx context.Context, req *v1.DictTypeDeleteReq) (res *v1.DictTypeDeleteRes, err error) {
	existing, err := s.getTypeEntity(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model("cl_dict_data").Ctx(ctx).Where("type_code", existing.Code).Delete(); err != nil {
			return err
		}
		_, err := tx.Model("cl_dict_type").Ctx(ctx).Where("id", req.Id).Delete()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// DataList 分页查询字典数据，可按 typeCode 精确过滤、keyword 匹配 label/value、status 过滤；按 sort/id 升序。
func (s *sDict) DataList(ctx context.Context, req *v1.DictDataListReq) (res *v1.DictDataListRes, err error) {
	page, pageSize := model.NormalizePage(req.Page, req.PageSize)
	m := g.DB().Model("cl_dict_data").Ctx(ctx)
	if typeCode := strings.TrimSpace(req.TypeCode); typeCode != "" {
		m = m.Where("type_code", typeCode)
	}
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		m = m.Where("(label LIKE ? OR value LIKE ?)", like, like)
	}
	if req.Status != nil {
		m = m.Where("status", *req.Status)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	rows, err := m.Order("sort ASC, id ASC").Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	list := make([]*model.DictDataItem, 0, len(rows))
	for _, row := range rows {
		var e entity.ClDictData
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		list = append(list, toDictDataItem(e))
	}
	result := model.DictDataListResult{List: list, Total: total, Page: page, PageSize: pageSize}
	return &result, nil
}

// DataCreate 创建字典数据；校验类型存在、label/value 非空、(typeCode,value) 唯一，status 缺省为 1。
func (s *sDict) DataCreate(ctx context.Context, req *v1.DictDataCreateReq) (res *v1.DictDataCreateRes, err error) {
	typeCode, err := normalizeRequired(req.TypeCode, "请输入字典类型编码")
	if err != nil {
		return nil, err
	}
	label, err := normalizeRequired(req.Label, "请输入字典标签")
	if err != nil {
		return nil, err
	}
	value, err := normalizeRequired(req.Value, "请输入字典键值")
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
	if err := s.ensureTypeExists(ctx, typeCode); err != nil {
		return nil, err
	}
	if err := s.ensureDataValueUnique(ctx, typeCode, value, 0); err != nil {
		return nil, err
	}
	result, err := g.DB().Model("cl_dict_data").Ctx(ctx).Data(g.Map{
		"type_code": typeCode, "label": label, "value": value, "sort": req.Sort,
		"status": status, "remark": strings.TrimSpace(req.Remark),
	}).Insert()
	if err != nil {
		return nil, err
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.getDataItem(ctx, newID)
}

// DataUpdate 更新字典数据；校验类型存在、(typeCode,value) 唯一忽略自身，status 必须为 0/1。
func (s *sDict) DataUpdate(ctx context.Context, req *v1.DictDataUpdateReq) (res *v1.DictDataUpdateRes, err error) {
	if _, err := s.getDataEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	typeCode, err := normalizeRequired(req.TypeCode, "请输入字典类型编码")
	if err != nil {
		return nil, err
	}
	label, err := normalizeRequired(req.Label, "请输入字典标签")
	if err != nil {
		return nil, err
	}
	value, err := normalizeRequired(req.Value, "请输入字典键值")
	if err != nil {
		return nil, err
	}
	if req.Status == nil {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "请选择状态")
	}
	status := *req.Status
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "状态只能为0或1")
	}
	if err := s.ensureTypeExists(ctx, typeCode); err != nil {
		return nil, err
	}
	if err := s.ensureDataValueUnique(ctx, typeCode, value, req.Id); err != nil {
		return nil, err
	}
	if _, err := g.DB().Model("cl_dict_data").Ctx(ctx).Data(g.Map{
		"type_code": typeCode, "label": label, "value": value, "sort": req.Sort,
		"status": status, "remark": strings.TrimSpace(req.Remark), "updated_at": gtime.Now(),
	}).Where("id", req.Id).Update(); err != nil {
		return nil, err
	}
	return s.getDataItem(ctx, req.Id)
}

// DataDelete 删除字典数据；不存在返回 40400。
func (s *sDict) DataDelete(ctx context.Context, req *v1.DictDataDeleteReq) (res *v1.DictDataDeleteRes, err error) {
	if _, err := s.getDataEntity(ctx, req.Id); err != nil {
		return nil, err
	}
	if _, err := g.DB().Model("cl_dict_data").Ctx(ctx).Where("id", req.Id).Delete(); err != nil {
		return nil, err
	}
	return &model.Empty{}, nil
}

// ByType 返回启用类型下 status=1 的字典数据（按 sort/id 升序）；类型不存在或禁用时返回空数组。
func (s *sDict) ByType(ctx context.Context, req *v1.DictByTypeReq) (res *v1.DictByTypeRes, err error) {
	result := v1.DictByTypeRes{}
	typeCode := strings.TrimSpace(req.TypeCode)
	if typeCode == "" {
		return &result, nil
	}
	n, err := g.DB().Model("cl_dict_type").Ctx(ctx).Where("code", typeCode).Where("status", 1).Count()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return &result, nil
	}
	rows, err := g.DB().Model("cl_dict_data").Ctx(ctx).Where("type_code", typeCode).Where("status", 1).
		Order("sort ASC, id ASC").All()
	if err != nil {
		return nil, err
	}
	items := make(v1.DictByTypeRes, 0, len(rows))
	for _, row := range rows {
		var e entity.ClDictData
		if err := row.Struct(&e); err != nil {
			return nil, err
		}
		items = append(items, toDictDataItem(e))
	}
	return &items, nil
}

func normalizeRequired(raw, message string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", gerror.NewCode(consts.CodeInvalidParam, message)
	}
	return value, nil
}

func (s *sDict) ensureTypeExists(ctx context.Context, code string) error {
	n, err := g.DB().Model("cl_dict_type").Ctx(ctx).Where("code", code).Count()
	if err != nil {
		return err
	}
	if n == 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "字典类型不存在")
	}
	return nil
}

func (s *sDict) ensureTypeCodeUnique(ctx context.Context, code string, excludeID int64) error {
	m := g.DB().Model("cl_dict_type").Ctx(ctx).Where("code", code)
	if excludeID > 0 {
		m = m.Where("id <> ?", excludeID)
	}
	n, err := m.Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return gerror.NewCode(consts.CodeBusiness, "字典类型编码已存在")
	}
	return nil
}

func (s *sDict) ensureDataValueUnique(ctx context.Context, typeCode, value string, excludeID int64) error {
	m := g.DB().Model("cl_dict_data").Ctx(ctx).Where("type_code", typeCode).Where("value", value)
	if excludeID > 0 {
		m = m.Where("id <> ?", excludeID)
	}
	n, err := m.Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return gerror.NewCode(consts.CodeBusiness, "字典数据已存在")
	}
	return nil
}

func (s *sDict) getTypeEntity(ctx context.Context, id int64) (*entity.ClDictType, error) {
	record, err := g.DB().Model("cl_dict_type").Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典类型不存在")
	}
	var e entity.ClDictType
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sDict) getTypeItem(ctx context.Context, id int64) (*model.DictTypeItem, error) {
	e, err := s.getTypeEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDictTypeItem(*e), nil
}

func (s *sDict) getDataEntity(ctx context.Context, id int64) (*entity.ClDictData, error) {
	record, err := g.DB().Model("cl_dict_data").Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典数据不存在")
	}
	var e entity.ClDictData
	if err := record.Struct(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *sDict) getDataItem(ctx context.Context, id int64) (*model.DictDataItem, error) {
	e, err := s.getDataEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDictDataItem(*e), nil
}

func toDictTypeItem(e entity.ClDictType) *model.DictTypeItem {
	return &model.DictTypeItem{
		Id: int64(e.Id), Code: e.Code, Name: e.Name, Status: e.Status, Remark: e.Remark,
		CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}

func toDictDataItem(e entity.ClDictData) *model.DictDataItem {
	return &model.DictDataItem{
		Id: int64(e.Id), TypeCode: e.TypeCode, Label: e.Label, Value: e.Value, Sort: e.Sort,
		Status: e.Status, Remark: e.Remark, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}
