// Package middleware 提供 Clavis 后端的 HTTP 中间件。
//
// 约定（详见 docs/architecture.md）：
//   - 中间件在 internal/cmd/router.go 的分组中按 CORS → RequestLog → Response → Auth → Permission 顺序挂载。
//   - Response 统一包装 {code, message, data} 并按 consts.HTTPStatus 设置 HTTP 状态；handler 已写响应（如 /auth/refresh）时跳过包装。
//   - Auth 的免登录白名单只在 auth.go 维护；接口权限判定在 permission.go，super_admin 直接放行。
package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/chang110/clavis/internal/consts"
	"github.com/chang110/clavis/internal/model"
)

// Response 返回统一响应包装中间件。
func Response() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		r.Middleware.Next()

		// handler 已自行写出响应（如 /auth/refresh 返回纯字符串）时不再包装。
		if r.Response.BufferLength() > 0 {
			return
		}

		var (
			err  = r.GetError()
			res  = r.GetHandlerResponse()
			code = consts.CodeOK
			msg  = "ok"
		)
		if err != nil {
			code = gerror.Code(err)
			if code == gcode.CodeNil {
				code = consts.CodeInternalError
			}
			if code == gcode.CodeValidationFailed {
				code = consts.CodeInvalidParam
			}
			msg = err.Error()
			if consts.HTTPStatus(code.Code()) >= http.StatusInternalServerError {
				g.Log().Errorf(r.Context(), "request failed: %+v", err)
			} else {
				g.Log().Warningf(r.Context(), "request failed: %s", err.Error())
			}
		} else if status := r.Response.Status; status != 0 && status != http.StatusOK {
			// 路由未匹配/方法不允许等框架层非 200 状态，转换为统一错误码。
			switch status {
			case http.StatusUnauthorized:
				code = consts.CodeUnauthorized
			case http.StatusForbidden:
				code = consts.CodeForbidden
			case http.StatusNotFound:
				code = consts.CodeNotFound
			default:
				code = consts.CodeInvalidParam
			}
			msg = code.Message()
			if msg == "" {
				msg = http.StatusText(status)
			}
		}

		r.Response.ClearBuffer()
		r.Response.Status = consts.HTTPStatus(code.Code())
		r.Response.WriteJson(model.Response{Code: code.Code(), Message: msg, Data: res})
	}
}
