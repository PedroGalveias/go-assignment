package service

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// parseUUIDParam reads a URL path parameter and validates that it is a UUID.
// On failure, it writes a 400 response and returns ok=false.
func parseUUIDParam(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	value := chi.URLParam(r, name)
	if _, err := uuid.Parse(value); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid %s: must be a UUID", name))
		return "", false
	}
	return value, true
}

// requireProviderID returns the provider ID from the request context.
// It is absent only if the ProviderContext middleware did not run; in that
// case it writes a 401 and returns ok=false.
func requireProviderID(w http.ResponseWriter, r *http.Request) (string, bool) {
	providerID, ok := ProviderIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "missing provider context")
		return "", false
	}
	return providerID, true
}

// decodeJSON decodes the request body into dest.
// On failure it writes a 400 response and returns ok=false.
func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}
