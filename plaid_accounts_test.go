package lunchmoney_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

const plaidAccountFixture = `{"id":119806,"date_linked":"2024-01-01","name":"Checking","type":"depository","subtype":"checking","mask":"1234","institution_name":"Bank","status":"active","last_import":"2025-06-25T17:00:04.000Z","balance":"100.0000","currency":"usd","to_base":100,"balance_last_update":"2025-06-25T17:00:04.000Z","limit":null,"plaid_last_successful_update":"2025-06-25T17:00:04.000Z","external_id":null,"created_at":"2024-01-01T00:00:00Z","updated_at":"2025-06-26T00:00:00Z"}`

func TestPlaidAccountsService_List(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"plaid_accounts":[` + plaidAccountFixture + `]}`))
	})
	resp, err := c.PlaidAccounts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertReq(t, r, "GET", "/plaid_accounts", "")
	if len(resp.PlaidAccounts) != 1 || resp.PlaidAccounts[0].Id != 119806 {
		t.Fatalf("unexpected: %+v", resp)
	}
}

func TestPlaidAccountsService_Get(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(plaidAccountFixture))
	})
	if _, err := c.PlaidAccounts.Get(context.Background(), 119806); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/plaid_accounts/119806", "")
}

func TestPlaidAccountsService_Fetch(t *testing.T) {
	t.Parallel()
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		p     *lunchmoney.FetchParams
		wantQ string
	}{
		{"nil", nil, ""},
		{"empty", &lunchmoney.FetchParams{}, ""},
		{"all-eligible", &lunchmoney.FetchParams{StartDate: &start, EndDate: &end}, "end_date=2024-12-31&start_date=2024-01-01"},
		{"with-id", &lunchmoney.FetchParams{AccountID: 119806}, "id=119806"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(204)
			})
			if err := c.PlaidAccounts.Fetch(context.Background(), tc.p); err != nil {
				t.Fatalf("Fetch: %v", err)
			}
			assertReq(t, r, "POST", "/plaid_accounts/fetch", tc.wantQ)
		})
	}
}
