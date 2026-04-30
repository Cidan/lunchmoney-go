package lunchmoney

import (
	"errors"
	"fmt"

	"github.com/Cidan/lunchmoney-go/auth"
)

// Re-export the auth sentinels so callers can use errors.Is without
// pulling in the auth package directly.
var (
	ErrNoAuthMode            = auth.ErrNoAuthMode
	ErrConflictingAuthModes  = auth.ErrConflictingAuthModes
	ErrAuthModeMismatch      = auth.ErrAuthModeMismatch
	ErrMissingContextToken   = auth.ErrMissingContextToken
	ErrMissingContextTokenID = auth.ErrMissingContextTokenID
	ErrOAuth2NotImplemented  = auth.ErrOAuth2NotImplemented
)

// APIError represents an HTTP error response from the Lunch Money API.
//
// The struct decodes the v2 errorResponseObject body. Use errors.As to
// recover the typed value:
//
//	var apiErr *lunchmoney.APIError
//	if errors.As(err, &apiErr) { ... }
type APIError struct {
	StatusCode int          `json:"-"`
	Message    string       `json:"message,omitempty"`
	Errors     []ErrorEntry `json:"errors,omitempty"`
	// Body holds the raw response body when JSON decoding fails so that
	// callers can still inspect the wire content.
	Body []byte `json:"-"`
}

// ErrorEntry is a single validation error from the Lunch Money API.
type ErrorEntry struct {
	ErrMsg       string         `json:"errMsg,omitempty"`
	InstancePath string         `json:"instancePath,omitempty"`
	SchemaPath   string         `json:"schemaPath,omitempty"`
	Keyword      string         `json:"keyword,omitempty"`
	Params       map[string]any `json:"params,omitempty"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("lunchmoney: HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("lunchmoney: HTTP %d", e.StatusCode)
}

// IsAPIError reports whether err is or wraps an [APIError].
func IsAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr)
}
