package model

// Response 是所有业务接口的统一响应体（POST /auth/refresh 的纯字符串响应除外）。
// 约定（详见 docs/architecture.md）：code=0 成功；非 0 为错误码；message 为提示信息；data 为业务数据。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
