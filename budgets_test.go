package lunchmoney_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

func TestBudgetsService_Settings(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"budget_period_granularity":"month","budget_income_option":"include","alignment":"calendar","reset_day_of_month":null,"primary_currency":"usd"}`))
	})
	if _, err := c.Budgets.Settings(context.Background()); err != nil {
		t.Fatalf("Settings: %v", err)
	}
	assertReq(t, r, "GET", "/budgets/settings", "")
}

func TestBudgetsService_Upsert(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"budget":{"start_date":"2024-01-01","amount":500,"currency":"usd"}}`))
	})
	if _, err := c.Budgets.Upsert(context.Background(), lunchmoney.UpsertBudgetParams{
		CategoryId: 1,
	}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	assertReq(t, r, "PUT", "/budgets", "")
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body: %v (%s)", err, r.body)
	}
	if _, ok := body["category_id"]; !ok {
		t.Errorf("body missing category_id: %s", r.body)
	}
}

func TestBudgetsService_Delete(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := c.Budgets.Delete(context.Background(), lunchmoney.DeleteBudgetParams{CategoryID: 5, StartDate: start}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertReq(t, r, "DELETE", "/budgets", "category_id=5&start_date=2024-01-01")
}
