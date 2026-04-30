// Package oauth2lm holds the OAuth2 surface for Lunch Money.
//
// OAuth2 support is not yet available upstream, so the operational helpers
// here all return [auth.ErrOAuth2NotImplemented]. The interfaces and
// configuration types are real: they exist so that the rest of the client
// can be wired through them and so that the eventual implementation drops
// in without an API break.
package oauth2lm

import (
	"context"
	"time"

	"github.com/Cidan/lunchmoney-go/auth"
)

// Config holds the OAuth2 application credentials and endpoints.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string

	// Endpoint, if zero, will be filled in once Lunch Money publishes
	// official URLs. The fields are exported so callers (or future
	// patches) can override them without an API break.
	Endpoint Endpoint
}

// Endpoint describes the OAuth2 authorize / token URLs for a provider.
type Endpoint struct {
	AuthURL  string
	TokenURL string
}

// Token is the credential carried for a single OAuth2-authorized session.
//
// The shape mirrors golang.org/x/oauth2.Token so that the eventual
// implementation can swap in either way without churn for callers.
type Token struct {
	AccessToken  string
	TokenType    string
	RefreshToken string
	Expiry       time.Time
}

// Valid reports whether the token has a non-empty access token and is not
// expired (with a small skew).
func (t *Token) Valid() bool {
	if t == nil || t.AccessToken == "" {
		return false
	}
	if t.Expiry.IsZero() {
		return true
	}
	return time.Now().Add(10 * time.Second).Before(t.Expiry)
}

// TokenSource yields a token, refreshing it as necessary. Mirrors the
// golang.org/x/oauth2.TokenSource shape.
type TokenSource interface {
	Token(ctx context.Context) (*Token, error)
}

// TokenStore is the multi-tenant counterpart to [TokenSource]: tokens are
// looked up by an opaque identifier (typically a user/account ID provided
// by the calling application). The store is responsible for persistence and
// must accept refresh write-backs via [TokenStore.Put].
type TokenStore interface {
	Get(ctx context.Context, id string) (*Token, error)
	Put(ctx context.Context, id string, t *Token) error
}

// AuthCodeURL would build the user-facing consent URL for the
// authorization-code flow. Stubbed.
func (c *Config) AuthCodeURL(state string) string {
	return ""
}

// Exchange would trade an authorization code for a [Token]. Stubbed.
func (c *Config) Exchange(ctx context.Context, code string) (*Token, error) {
	return nil, auth.ErrOAuth2NotImplemented
}

// TokenSource builds a refreshing source from a static seed token. The
// returned source's [TokenSource.Token] will currently always return
// [auth.ErrOAuth2NotImplemented]; once the upstream OAuth2 endpoints exist,
// this can begin returning live, refreshed tokens.
func (c *Config) TokenSource(ctx context.Context, seed *Token) TokenSource {
	return &stubSource{cfg: c, seed: seed}
}

// SourceFromStore builds a TokenSource that reads a token by ID from the
// provided store. The returned source currently returns
// [auth.ErrOAuth2NotImplemented] from its Token method; the underlying
// resolver is wired through the lunchmoney client so that the client's
// stateless TokenStore mode is fully exercised in tests today.
func (c *Config) SourceFromStore(store TokenStore, id string) TokenSource {
	return &stubStoreSource{cfg: c, store: store, id: id}
}

type stubSource struct {
	cfg  *Config
	seed *Token
}

func (s *stubSource) Token(ctx context.Context) (*Token, error) {
	return nil, auth.ErrOAuth2NotImplemented
}

type stubStoreSource struct {
	cfg   *Config
	store TokenStore
	id    string
}

func (s *stubStoreSource) Token(ctx context.Context) (*Token, error) {
	return nil, auth.ErrOAuth2NotImplemented
}
