package service

import (
	"encoding/json"
	"net/http"
)

// errorResponse is the JSON body returned for any error.
type errorResponse struct {
	Error string `json:"error"`
}

// writeJSON serializes v to JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// writeError writes a JSON error response with the given status code.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
