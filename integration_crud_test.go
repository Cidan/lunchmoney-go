//go:build integration_crud

// CRUD coverage against the live mock. Gated behind a separate build tag
// because the mock's per-token rate limit (~10 reqs / 40s) makes the full
// suite slow and occasionally flaky. Run with:
//
//	go test -tags=integration_crud -p 1 ./...
//
// The mock is static — Create responses do not persist into the server's
// read state, so we cannot round-trip a freshly-created ID through
// Get/Update/Delete. The tests below split into two patterns:
//
//  1. Create-shape tests assert the request body is accepted by the mock's
//     OpenAPI validator (catches payload regressions that pure httptest
//     unit tests cannot).
//  2. Get/Update/Delete tests use stable fixture IDs observed on the live
//     mock (e.g. category 86, manual account 219807, tag 94317).
//
// Where the typed Create method has a oneOf-wrapped field that cannot be
// populated from the public surface (Balance / Amount on ManualAccounts,
// Transactions, Budgets), we route through Client.RawJSON.
package lunchmoney_test

import (
	"context"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

func TestIntegrationCRUD_Categories(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	if _, err := c.Categories.Create(ctx, lunchmoney.CreateCategoryParams{Name: "API Created"}); err != nil {
		t.Fatalf("Categories.Create: %v", err)
	}
	if _, err := c.Categories.Get(ctx, 86); err != nil {
		t.Fatalf("Categories.Get(86): %v", err)
	}
	rename := "API Renamed"
	if _, err := c.Categories.Update(ctx, 86, lunchmoney.UpdateCategoryParams{Name: &rename}); err != nil {
		t.Fatalf("Categories.Update(86): %v", err)
	}
	if err := c.Categories.Delete(ctx, 86, &lunchmoney.DeleteCategoryParams{Force: true}); err != nil {
		t.Fatalf("Categories.Delete(86, force): %v", err)
	}
}

func TestIntegrationCRUD_ManualAccounts(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	createBody := map[string]any{
		"name":    "API created Account",
		"type":    "cash",
		"balance": "100",
	}
	if err := c.RawJSON(ctx, "POST", "/manual_accounts", createBody, nil); err != nil {
		t.Fatalf("ManualAccounts.Create (raw): %v", err)
	}
	if _, err := c.ManualAccounts.Get(ctx, 219807); err != nil {
		t.Fatalf("ManualAccounts.Get(219807): %v", err)
	}
	updateBody := map[string]any{"name": "API Cash Renamed"}
	if err := c.RawJSON(ctx, "PUT", "/manual_accounts/219807", updateBody, nil); err != nil {
		t.Fatalf("ManualAccounts.Update(219807) (raw): %v", err)
	}
	if err := c.ManualAccounts.Delete(ctx, 219807, nil); err != nil {
		t.Fatalf("ManualAccounts.Delete(219807): %v", err)
	}
}

func TestIntegrationCRUD_Tags(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	uniqueName := "API Created Tag " + time.Now().UTC().Format("20060102T150405.000000000")
	if _, err := c.Tags.Create(ctx, lunchmoney.CreateTagParams{Name: uniqueName}); err != nil {
		t.Fatalf("Tags.Create: %v", err)
	}
	if _, err := c.Tags.Get(ctx, 94317); err != nil {
		t.Fatalf("Tags.Get(94317): %v", err)
	}
	rename := "API Tag Renamed"
	if _, err := c.Tags.Update(ctx, 94317, lunchmoney.UpdateTagParams{Name: &rename}); err != nil {
		t.Fatalf("Tags.Update(94317): %v", err)
	}
	if err := c.Tags.Delete(ctx, 94317, &lunchmoney.DeleteTagParams{Force: true}); err != nil {
		t.Fatalf("Tags.Delete(94317, force): %v", err)
	}
}

func TestIntegrationCRUD_Transactions(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	createBody := map[string]any{
		"transactions": []map[string]any{{
			"date":   "2024-12-01",
			"payee":  "API Test Coffee",
			"amount": "4.25",
		}},
	}
	if err := c.RawJSON(ctx, "POST", "/transactions", createBody, nil); err != nil {
		t.Fatalf("Transactions.Create (raw): %v", err)
	}
	if _, err := c.Transactions.Get(ctx, 2112150655, nil); err != nil {
		t.Fatalf("Transactions.Get(fixture): %v", err)
	}
	notes := "via API integration test"
	updateBody := map[string]any{"notes": notes}
	if err := c.RawJSON(ctx, "PUT", "/transactions/2112150655", updateBody, nil); err != nil {
		t.Fatalf("Transactions.UpdateTransaction (raw): %v", err)
	}
	if err := c.Transactions.Delete(ctx, 2112150655); err != nil {
		t.Fatalf("Transactions.Delete: %v", err)
	}
}

func TestIntegrationCRUD_Budgets(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	body := map[string]any{
		"start_date":  "2025-01-01",
		"category_id": 315177,
		"amount":      500,
		"currency":    "usd",
	}
	if err := c.RawJSON(ctx, "PUT", "/budgets", body, nil); err != nil {
		t.Fatalf("Budgets.Upsert (raw): %v", err)
	}
	start, _ := time.Parse("2006-01-02", "2025-01-01")
	if err := c.Budgets.Delete(ctx, lunchmoney.DeleteBudgetParams{CategoryID: 315177, StartDate: start}); err != nil {
		t.Fatalf("Budgets.Delete: %v", err)
	}
}

func TestIntegrationCRUD_Recurring_Get(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if _, err := c.RecurringItems.Get(ctx, 994069, nil); err != nil {
		t.Fatalf("RecurringItems.Get(994069): %v", err)
	}
}

func TestIntegrationCRUD_PlaidAccounts_Get(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if _, err := c.PlaidAccounts.Get(ctx, 119806); err != nil {
		t.Fatalf("PlaidAccounts.Get(119806): %v", err)
	}
}
