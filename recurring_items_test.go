package lunchmoney_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

const recurringFixture = `{"id":1,"start_date":"2024-01-01","end_date":null,"cadence":"monthly","payee":"Rent","amount":"1500.0000","currency":"usd","to_base":1500,"category_id":1,"manual_account_id":null,"plaid_account_id":119806,"description":null,"billing_date":"2024-01-01","type":"cleared","original_name":null,"source":"manual","notes":null,"matching":null,"transaction_criteria_granularity":"month","is_subscription":false,"updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","status":"active"}`

func TestRecurringService_List(t *testing.T) {
	t.Parallel()
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	suggested := true
	cases := []struct {
		name  string
		p     *lunchmoney.ListRecurringParams
		wantQ string
	}{
		{"nil", nil, ""},
		{"dates", &lunchmoney.ListRecurringParams{StartDate: &start, EndDate: &end}, "end_date=2024-12-31&start_date=2024-01-01"},
		{"with-suggested", &lunchmoney.ListRecurringParams{IncludeSuggested: &suggested}, "include_suggested=true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"recurring_items":[` + recurringFixture + `]}`))
			})
			if _, err := c.RecurringItems.List(context.Background(), tc.p); err != nil {
				t.Fatalf("List: %v", err)
			}
			assertReq(t, r, "GET", "/recurring_items", tc.wantQ)
		})
	}
}

func TestRecurringService_Get(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(recurringFixture))
	})
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)
	if _, err := c.RecurringItems.Get(context.Background(), 1, &lunchmoney.GetRecurringParams{StartDate: &start, EndDate: &end}); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/recurring_items/1", "end_date=2024-01-31&start_date=2024-01-01")
}

func TestRecurringService_Get_Nil(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(recurringFixture))
	})
	if _, err := c.RecurringItems.Get(context.Background(), 1, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/recurring_items/1", "")
}
