// Package consts 定义项目常量与错误码。
//
// 约定（详见 docs/architecture.md 与 docs/backend.md）：
//   - 错误码基于 gcode.New：0 成功；40000+ 参数/请求非法（HTTP 400）；40100 未认证（HTTP 401）；
//     40300 无权限（HTTP 403）；40400 资源不存在（HTTP 404）；50000 服务内部错误（HTTP 500）；1xxxx 业务错误（HTTP 200）。
//   - 新增错误码必须同步 docs/architecture.md 的错误码表。
//   - 错误码到 HTTP 状态的唯一映射是本文件 HTTPStatus，middleware.Response 只调用它。
package consts

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
)

var (
	CodeOK            = gcode.New(0, "ok", nil)
	CodeBusiness      = gcode.New(10000, "业务错误", nil)
	CodeInvalidParam  = gcode.New(40000, "参数校验失败", nil)
	CodeUnauthorized  = gcode.New(40100, "未认证", nil)
	CodeForbidden     = gcode.New(40300, "无权限", nil)
	CodeNotFound      = gcode.New(40400, "资源不存在", nil)
	CodeInternalError = gcode.New(50000, "服务内部错误", nil)
)

// HTTPStatus 返回错误码对应的 HTTP 状态码。
func HTTPStatus(code int) int {
	switch {
	case code == 0:
		return http.StatusOK
	case code == CodeUnauthorized.Code():
		return http.StatusUnauthorized
	case code == CodeForbidden.Code():
		return http.StatusForbidden
	case code == CodeNotFound.Code():
		return http.StatusNotFound
	case code >= 40000 && code < 50000:
		return http.StatusBadRequest
	case code >= 50000:
		return http.StatusInternalServerError
	default:
		return http.StatusOK
	}
}
