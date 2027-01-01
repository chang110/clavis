// 文件约定（详见 docs/architecture.md）：
//   - 职责：透传/生成 X-Request-Id，记录 method、path、HTTP 状态码与耗时到 glog。
//   - 挂载位置：router.go 中位于 Response 外层（CORS → RequestLog → Response → Auth → Permission），确保记录最终状态码。
//   - 禁止：不要吞掉或改写 handler 错误/响应。
package middleware

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

// HeaderRequestId 是请求 ID 的 HTTP 头名。
const HeaderRequestId = "X-Request-Id"

// RequestLog 返回请求日志中间件。
func RequestLog() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		start := time.Now()
		requestId := r.Header.Get(HeaderRequestId)
		if requestId == "" {
			requestId = guid.S()
		}
		r.Response.Header().Set(HeaderRequestId, requestId)
		r.SetCtxVar("requestId", requestId)

		r.Middleware.Next()

		g.Log().Infof(r.Context(), "requestId=%s method=%s path=%s status=%d cost=%s",
			requestId, r.Method, r.URL.Path, r.Response.Status, time.Since(start).Round(time.Millisecond))
	}
}
