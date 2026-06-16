package service

import "context"

// contextKey is an unexported type for context keys defined in this package.
// Using a private type (not a plain string) prevents collisions with keys
// set by other packages on the same context.
type contextKey string

const providerIDKey contextKey = "provider_id"

func withProviderID(ctx context.Context, providerID string) context.Context {
	return context.WithValue(ctx, providerIDKey, providerID)
}

func ProviderIDFromContext(ctx context.Context) (providerID string, ok bool) {
	providerID, ok = ctx.Value(providerIDKey).(string)
	return providerID, ok
}
