package web

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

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
