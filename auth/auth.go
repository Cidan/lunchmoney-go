// Package auth carries authentication values across the request boundary.
//
// The lunchmoney client picks exactly one auth mode at construction time
// (static, context, OAuth2 stateful, OAuth2 stateless) and validates each
// outgoing call against that mode using the helpers below.
package auth

import (
	"context"
	"errors"
)

type tokenKey struct{}
type tokenIDKey struct{}

// WithToken returns ctx augmented with a raw bearer token.
//
// Use only with the ContextAuth client mode; supplying a token to a client
// that was not configured for ContextAuth will fail with [ErrAuthModeMismatch].
func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}

// TokenFromContext returns the token previously attached with [WithToken].
func TokenFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(tokenKey{}).(string)
	return v, ok && v != ""
}

// WithTokenID returns ctx augmented with a token identifier.
//
// Use only with the TokenStore client mode; the client uses this ID to look
// up the corresponding token via the configured store on each call.
func WithTokenID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, tokenIDKey{}, id)
}

// TokenIDFromContext returns the token identifier previously attached with
// [WithTokenID].
func TokenIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(tokenIDKey{}).(string)
	return v, ok && v != ""
}

// HasToken reports whether ctx carries a raw bearer token.
func HasToken(ctx context.Context) bool {
	_, ok := TokenFromContext(ctx)
	return ok
}

// HasTokenID reports whether ctx carries a token identifier.
func HasTokenID(ctx context.Context) bool {
	_, ok := TokenIDFromContext(ctx)
	return ok
}

// Sentinel errors. They are exported here so that callers can use
// [errors.Is] without importing the root package, and the root package
// re-exports them for ergonomic use.

// ErrNoAuthMode is returned by NewClient when no auth option was supplied.
var ErrNoAuthMode = errors.New("lunchmoney: NewClient requires exactly one auth option")

// ErrConflictingAuthModes is returned by NewClient when more than one auth
// option was supplied. Auth modes are mutually exclusive — there is no
// fallback or precedence between them.
var ErrConflictingAuthModes = errors.New("lunchmoney: more than one auth option supplied; modes are mutually exclusive")

// ErrAuthModeMismatch is returned per-call when the context carries values
// inconsistent with the client's configured auth mode (e.g. a static-token
// client called with auth.WithToken in ctx, or a TokenStore client called
// with a raw token in ctx).
var ErrAuthModeMismatch = errors.New("lunchmoney: context values do not match client auth mode")

// ErrMissingContextToken is returned per-call when a ContextAuth client is
// invoked without a token attached via [WithToken].
var ErrMissingContextToken = errors.New("lunchmoney: ContextAuth requires auth.WithToken on the call context")

// ErrMissingContextTokenID is returned per-call when a TokenStore client is
// invoked without a token ID attached via [WithTokenID].
var ErrMissingContextTokenID = errors.New("lunchmoney: TokenStore requires auth.WithTokenID on the call context")

// ErrOAuth2NotImplemented is returned by every OAuth2 path that has not
// yet been built out.
var ErrOAuth2NotImplemented = errors.New("lunchmoney: OAuth2 support is stubbed and not implemented")
