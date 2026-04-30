package lunchmoney

import (
	"net/http"

	"github.com/Cidan/lunchmoney-go/oauth2lm"
)

// Default endpoints.
const (
	// DefaultBaseURL is the production v2 API base URL.
	DefaultBaseURL = "https://api.lunchmoney.dev/v2"
	// MockBaseURL is the static mock v2 API base URL. The mock requires
	// any bearer token of >=11 characters.
	MockBaseURL = "https://mock.lunchmoney.dev/v2"

	// DefaultUserAgent is the User-Agent header sent unless WithUserAgent
	// is supplied.
	DefaultUserAgent = "lunchmoney-go/0.1"
)

// authMode discriminates the four mutually-exclusive auth modes.
type authMode int

const (
	authModeUnset authMode = iota
	authModeStatic
	authModeContext
	authModeTokenSource
	authModeTokenStore
)

func (m authMode) String() string {
	switch m {
	case authModeStatic:
		return "static"
	case authModeContext:
		return "context"
	case authModeTokenSource:
		return "oauth2-token-source"
	case authModeTokenStore:
		return "oauth2-token-store"
	default:
		return "unset"
	}
}

// Option mutates a [Client] during construction.
type Option func(*Client) error

// WithBaseURL overrides the API base URL. Useful for [MockBaseURL] or
// pointing at a private fixture server.
func WithBaseURL(u string) Option {
	return func(c *Client) error {
		c.baseURL = u
		return nil
	}
}

// WithMockServer is a convenience for WithBaseURL(MockBaseURL).
func WithMockServer() Option {
	return WithBaseURL(MockBaseURL)
}

// WithHTTPClient overrides the underlying *http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) error {
		if h != nil {
			c.httpClient = h
		}
		return nil
	}
}

// WithUserAgent overrides the User-Agent header sent on each request.
func WithUserAgent(ua string) Option {
	return func(c *Client) error {
		c.userAgent = ua
		return nil
	}
}

// WithStaticToken configures the client with a single bearer token used
// for every request. Mutually exclusive with the other auth options.
func WithStaticToken(token string) Option {
	return func(c *Client) error {
		if err := c.declareAuthMode(authModeStatic); err != nil {
			return err
		}
		c.staticToken = token
		return nil
	}
}

// WithContextAuth configures the client to require a per-call token
// supplied via auth.WithToken on the request context. Mutually exclusive
// with the other auth options.
func WithContextAuth() Option {
	return func(c *Client) error {
		return c.declareAuthMode(authModeContext)
	}
}

// WithTokenSource configures the client with an OAuth2 token source.
// Mutually exclusive with the other auth options.
func WithTokenSource(src oauth2lm.TokenSource) Option {
	return func(c *Client) error {
		if err := c.declareAuthMode(authModeTokenSource); err != nil {
			return err
		}
		c.tokenSource = src
		return nil
	}
}

// WithTokenStore configures the client with an OAuth2 token store keyed by
// an identifier supplied per-call via auth.WithTokenID. Mutually exclusive
// with the other auth options.
func WithTokenStore(cfg *oauth2lm.Config, store oauth2lm.TokenStore) Option {
	return func(c *Client) error {
		if err := c.declareAuthMode(authModeTokenStore); err != nil {
			return err
		}
		c.oauth2Config = cfg
		c.tokenStore = store
		return nil
	}
}
