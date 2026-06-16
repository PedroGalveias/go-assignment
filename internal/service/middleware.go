package service

import (
	"net/http"

	"github.com/google/uuid"
)

// providerHeader carries the tenant identifier on each request.
const providerHeader = "X-Provider-ID"

// ProviderContext extracts the provider ID from the request header, validates
//
//	that it is a well-formed UUID, and stores it in the request context.
//
// Requests without a valid provider ID are rejected.
// This is deliberately simplified. JWT decoding logic would be added here in a real project.
func ProviderContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerID := r.Header.Get(providerHeader)
		if providerID == "" {
			writeError(w, http.StatusUnauthorized, "missing X-Provider-ID header")
			return
		}

		if _, err := uuid.Parse(providerID); err != nil {
			writeError(w, http.StatusBadRequest, "invalid X-Provider-ID header: must be a UUID")
			return
		}

		ctx := withProviderID(r.Context(), providerID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
