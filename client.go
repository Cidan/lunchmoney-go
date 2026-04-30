// Package lunchmoney is a Go client for the Lunch Money v2 API.
//
// See README.md for an overview of the four mutually-exclusive
// authentication modes.
package lunchmoney

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Cidan/lunchmoney-go/auth"
	"github.com/Cidan/lunchmoney-go/oauth2lm"
)

const (
	// maxRetryOn429 caps how many times do() retries a 429 response.
	maxRetryOn429 = 3
	// retryAfterCap is the upper bound on the wait time we honour from
	// a Retry-After header, to keep stuck callers from blocking forever
	// on a misbehaving upstream.
	retryAfterCap = 30 * time.Second
	// retryAfterDefault is used when a 429 arrives with no Retry-After
	// header set.
	retryAfterDefault = 1 * time.Second
)

// waitForRetry sleeps for the duration described by the Retry-After header
// (or [retryAfterDefault]), capped at [retryAfterCap]. It returns ctx.Err()
// if the context is cancelled while waiting.
func waitForRetry(ctx context.Context, header string) error {
	wait := retryAfterDefault
	if header != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && secs > 0 {
			wait = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(header); err == nil {
			if d := time.Until(t); d > 0 {
				wait = d
			}
		}
	}
	if wait > retryAfterCap {
		wait = retryAfterCap
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Client is the Lunch Money API client.
//
// Construct one with [NewClient]. A Client is safe for concurrent use.
type Client struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string

	// Auth state. Exactly one of {staticToken set, mode==context,
	// tokenSource set, tokenStore set} is true after a successful
	// NewClient call.
	mode         authMode
	staticToken  string
	tokenSource  oauth2lm.TokenSource
	tokenStore   oauth2lm.TokenStore
	oauth2Config *oauth2lm.Config

	// Resource services. Pointers to the parent are stored so each
	// service can call into the shared transport.
	Me             *MeService
	Summary        *SummaryService
	Categories     *CategoriesService
	ManualAccounts *ManualAccountsService
	PlaidAccounts  *PlaidAccountsService
	Transactions   *TransactionsService
	Tags           *TagsService
	RecurringItems *RecurringItemsService
	Budgets        *BudgetsService
}

// NewClient constructs a Client.
//
// Exactly one auth option must be supplied:
//   - [WithStaticToken]
//   - [WithContextAuth]
//   - [WithTokenSource]
//   - [WithTokenStore]
//
// Supplying zero returns [ErrNoAuthMode]; supplying more than one returns
// [ErrConflictingAuthModes].
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  DefaultUserAgent,
	}
	for _, o := range opts {
		if err := o(c); err != nil {
			return nil, err
		}
	}
	if c.mode == authModeUnset {
		return nil, ErrNoAuthMode
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")

	c.Me = &MeService{client: c}
	c.Summary = &SummaryService{client: c}
	c.Categories = &CategoriesService{client: c}
	c.ManualAccounts = &ManualAccountsService{client: c}
	c.PlaidAccounts = &PlaidAccountsService{client: c}
	c.Transactions = &TransactionsService{client: c}
	c.Tags = &TagsService{client: c}
	c.RecurringItems = &RecurringItemsService{client: c}
	c.Budgets = &BudgetsService{client: c}

	return c, nil
}

// declareAuthMode is called by each auth-mode option to record its
// election; second/third/etc. calls return ErrConflictingAuthModes.
func (c *Client) declareAuthMode(m authMode) error {
	if c.mode != authModeUnset {
		return ErrConflictingAuthModes
	}
	c.mode = m
	return nil
}

// resolveToken returns the bearer token to use for a request and validates
// the request context against the client's auth mode.
func (c *Client) resolveToken(ctx context.Context) (string, error) {
	hasTok := auth.HasToken(ctx)
	hasID := auth.HasTokenID(ctx)

	switch c.mode {
	case authModeStatic:
		if hasTok || hasID {
			return "", fmt.Errorf("%w: static client received token/tokenID in context", ErrAuthModeMismatch)
		}
		return c.staticToken, nil

	case authModeContext:
		if hasID {
			return "", fmt.Errorf("%w: ContextAuth client received tokenID in context", ErrAuthModeMismatch)
		}
		tok, ok := auth.TokenFromContext(ctx)
		if !ok {
			return "", ErrMissingContextToken
		}
		return tok, nil

	case authModeTokenSource:
		if hasTok || hasID {
			return "", fmt.Errorf("%w: TokenSource client received token/tokenID in context", ErrAuthModeMismatch)
		}
		if c.tokenSource == nil {
			return "", ErrOAuth2NotImplemented
		}
		t, err := c.tokenSource.Token(ctx)
		if err != nil {
			return "", err
		}
		return t.AccessToken, nil

	case authModeTokenStore:
		if hasTok {
			return "", fmt.Errorf("%w: TokenStore client received raw token in context", ErrAuthModeMismatch)
		}
		id, ok := auth.TokenIDFromContext(ctx)
		if !ok {
			return "", ErrMissingContextTokenID
		}
		if c.tokenStore == nil {
			return "", ErrOAuth2NotImplemented
		}
		t, err := c.tokenStore.Get(ctx, id)
		if err != nil {
			return "", err
		}
		if t == nil || !t.Valid() {
			// In a real implementation, this is where a refresh would
			// happen via c.oauth2Config and the result written back via
			// store.Put. For now: not implemented.
			return "", ErrOAuth2NotImplemented
		}
		return t.AccessToken, nil

	default:
		return "", ErrNoAuthMode
	}
}

// AuthMode returns a string describing the configured auth mode (e.g.
// "static", "context"). Useful for logging.
func (c *Client) AuthMode() string { return c.mode.String() }

// BaseURL returns the configured API base URL.
func (c *Client) BaseURL() string { return c.baseURL }

// RawJSON executes an arbitrary JSON request against the API. Provided as
// an escape hatch when typed methods do not cover a need (for example, the
// transaction insert endpoint, whose generated request type uses a oneOf
// wrapper that is not directly constructible). body and out are JSON-
// serialised the same way as the typed methods.
func (c *Client) RawJSON(ctx context.Context, method, path string, body, out any) error {
	return c.do(ctx, method, path, nil, body, out)
}

// do executes an HTTP request against the API. body may be nil. If out is
// non-nil and the response is a 2xx with a JSON body, the body is decoded
// into out.
//
// On a 429 response, the call is retried up to maxRetryOn429 times,
// honouring the server's Retry-After header (capped at retryAfterCap).
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	tok, err := c.resolveToken(ctx)
	if err != nil {
		return err
	}

	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var bodyBytes []byte
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("lunchmoney: marshal request body: %w", err)
		}
	}

	for attempt := 0; ; attempt++ {
		var reqBody io.Reader
		if bodyBytes != nil {
			reqBody = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
		if err != nil {
			return fmt.Errorf("lunchmoney: build request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("lunchmoney: http call: %w", err)
		}
		respBytes, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("lunchmoney: read response: %w", readErr)
		}

		if resp.StatusCode == 429 && attempt < maxRetryOn429 {
			if err := waitForRetry(ctx, resp.Header.Get("Retry-After")); err != nil {
				return err
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			apiErr := &APIError{StatusCode: resp.StatusCode, Body: respBytes}
			if len(respBytes) > 0 {
				_ = json.Unmarshal(respBytes, apiErr)
			}
			return apiErr
		}
		if out == nil || len(respBytes) == 0 {
			return nil
		}
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("lunchmoney: decode response: %w", err)
		}
		return nil
	}
}

// doMultipart executes a multipart/form-data request. fields holds simple
// form fields and files holds named file uploads.
func (c *Client) doMultipart(ctx context.Context, method, path string, fields map[string]string, files []multipartFile, out any) error {
	tok, err := c.resolveToken(ctx)
	if err != nil {
		return err
	}

	body, contentType, err := buildMultipart(fields, files)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("lunchmoney: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Content-Type", contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("lunchmoney: http call: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("lunchmoney: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Body: respBytes}
		if len(respBytes) > 0 {
			_ = json.Unmarshal(respBytes, apiErr)
		}
		return apiErr
	}
	if out == nil || len(respBytes) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBytes, out); err != nil {
		return fmt.Errorf("lunchmoney: decode response: %w", err)
	}
	return nil
}
