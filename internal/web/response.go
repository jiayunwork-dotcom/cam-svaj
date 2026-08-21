package web

import (
	"encoding/json"
	"net/http"
)

// writeJSON 以 application/json 写回任意可序列化值。序列化失败
// 视为内部错误，返回 500 而不是半截响应体。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// 头部已写出，无法再改状态码；记录即可。
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

// handleExamples 返回内置算例名列表与全部规律名，供页面下拉框
// 渲染。算例内容由前端在页面加载时经 fetch 直接取 JSON 文件。
func (s *Server) handleExamples(w http.ResponseWriter, r *http.Request) {
	names := make([]string, 0, len(s.assets.Examples))
	for name := range s.assets.Examples {
		names = append(names, name)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"examples": names,
		"profiles": knownProfiles(),
	})
}
