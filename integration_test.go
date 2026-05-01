//go:build integration || integration_crud

// Package lunchmoney integration tests hit the live Lunch Money mock server
// at https://mock.lunchmoney.dev/v2. The mock requires any bearer token of
// at least 11 characters; we send "TESTTOKEN1234".
//
// Two flavours:
//
//   - go test -tags=integration ./...           — fast read-only suite
//   - go test -tags=integration_crud ./...      — full CRUD suite (slower; mock-rate-limit-bound)
//
// Both flavours run the read-only tests in this file. The heavier CRUD
// suite lives in integration_crud_test.go and only builds when the
// integration_crud tag is set.
package lunchmoney_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

const integrationBearer = "TESTTOKEN1234"

// The mock server enforces a token-bucket rate limit (roughly 10 reqs per
// 40s window per token). Pacing per-test isn't enough because each test
// makes several calls; pacing per-HTTP-request via a custom transport
// keeps us under the limit regardless of how many calls a test issues.
//
// 4.5s ≈ one call per documented bucket slot (~10/40s), with a small
// safety margin for clock drift and burst arrivals from parallel tests.
var (
	integrationPaceInterval = 4500 * time.Millisecond
	integrationLastCall     time.Time
	integrationMu           sync.Mutex
)

type pacedTransport struct{ base http.RoundTripper }

func (p pacedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	integrationMu.Lock()
	wait := integrationPaceInterval - time.Since(integrationLastCall)
	if wait > 0 {
		time.Sleep(wait)
	}
	integrationLastCall = time.Now()
	integrationMu.Unlock()
	return p.base.RoundTrip(r)
}

func newIntegrationClient(t *testing.T) *lunchmoney.Client {
	t.Helper()
	httpc := &http.Client{
		Transport: pacedTransport{base: http.DefaultTransport},
		Timeout:   60 * time.Second,
	}
	c, err := lunchmoney.NewClient(
		lunchmoney.WithMockServer(),
		lunchmoney.WithStaticToken(integrationBearer),
		lunchmoney.WithHTTPClient(httpc),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestIntegration_Me_Get(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	user, err := c.Me.Get(ctx)
	if err != nil {
		t.Fatalf("Me.Get: %v", err)
	}
	if user.Id == 0 {
		t.Errorf("user.Id is zero")
	}
	if user.Email == "" {
		t.Errorf("user.Email is empty")
	}
}

func TestIntegration_Categories_List(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := c.Categories.List(ctx, nil)
	if err != nil {
		t.Fatalf("Categories.List: %v", err)
	}
	if len(resp.Categories) == 0 {
		t.Fatal("expected at least one category")
	}
}

func TestIntegration_Transactions_List(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := c.Transactions.List(ctx, nil)
	if err != nil {
		t.Fatalf("Transactions.List: %v", err)
	}
	if resp == nil {
		t.Fatal("nil response")
	}
}

func TestIntegration_Tags_List(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := c.Tags.List(ctx); err != nil {
		t.Fatalf("Tags.List: %v", err)
	}
}

func TestIntegration_Budgets_Settings(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := c.Budgets.Settings(ctx); err != nil {
		t.Fatalf("Budgets.Settings: %v", err)
	}
}

func TestIntegration_ManualAccounts_List(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := c.ManualAccounts.List(ctx); err != nil {
		t.Fatalf("ManualAccounts.List: %v", err)
	}
}

func TestIntegration_PlaidAccounts_List(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := c.PlaidAccounts.List(ctx); err != nil {
		t.Fatalf("PlaidAccounts.List: %v", err)
	}
}

func TestIntegration_Recurring_List(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := c.RecurringItems.List(ctx, nil); err != nil {
		t.Fatalf("RecurringItems.List: %v", err)
	}
}

func TestIntegration_Summary_Get(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start, _ := time.Parse("2006-01-02", "2025-07-01")
	end, _ := time.Parse("2006-01-02", "2025-07-31")
	if _, err := c.Summary.Get(ctx, lunchmoney.SummaryParams{StartDate: start, EndDate: end}); err != nil {
		t.Fatalf("Summary.Get: %v", err)
	}
}
