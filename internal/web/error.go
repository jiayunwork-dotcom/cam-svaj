package web

import (
	"net/http"
)

// ErrorResponse 是统一的错误体：error 字段携带人类可读的失败
// 原因。前端与 curl 都只认这一个字段，失败路径永远可见。
type ErrorResponse struct {
	Error string `json:"error"`
}

// writeError 以 error JSON 写回失败响应。状态码随错误类型走：
// 参数类错误 400，方法不允许 405，其余 500。
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

// MethodNotAllowed 是 405 的快捷写法，文案固定便于测试断言。
func MethodNotAllowed(w http.ResponseWriter, route string) {
	writeError(w, http.StatusMethodNotAllowed, "use POST for "+route)
}
