package lunchmoney_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

func TestSummaryService_Get_Required(t *testing.T) {
	t.Parallel()
	c, _ := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"categories":[]}`))
	})
	_, err := c.Summary.Get(context.Background(), lunchmoney.SummaryParams{})
	if err == nil {
		t.Fatal("expected error for missing required dates")
	}
}

func TestSummaryService_Get_AllFlags(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"categories":[]}`))
	})
	start := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC)
	_, err := c.Summary.Get(context.Background(), lunchmoney.SummaryParams{
		StartDate:                 start,
		EndDate:                   end,
		IncludeExcludeFromBudgets: true,
		IncludeOccurrences:        true,
		IncludePastBudgetDates:    true,
		IncludeTotals:             true,
		IncludeRolloverPool:       true,
	})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/summary", "end_date=2025-07-31&include_exclude_from_budgets=true&include_occurrences=true&include_past_budget_dates=true&include_rollover_pool=true&include_totals=true&start_date=2025-07-01")
}

func TestSummaryService_Get_RequiredOnly(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"categories":[]}`))
	})
	start := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC)
	if _, err := c.Summary.Get(context.Background(), lunchmoney.SummaryParams{StartDate: start, EndDate: end}); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/summary", "end_date=2025-07-31&start_date=2025-07-01")
}
