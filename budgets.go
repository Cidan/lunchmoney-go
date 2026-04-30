package lunchmoney

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// BudgetsService exposes the /budgets and /budgets/settings resources.
type BudgetsService struct {
	client *Client
}

// Settings returns the user's budget settings configuration.
func (s *BudgetsService) Settings(ctx context.Context) (*BudgetSettings, error) {
	var out BudgetSettings
	if err := s.client.do(ctx, "GET", "/budgets/settings", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Upsert creates or updates a budget for a category for the given period.
func (s *BudgetsService) Upsert(ctx context.Context, body UpsertBudgetParams) (*Budget, error) {
	var out Budget
	if err := s.client.do(ctx, "PUT", "/budgets", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteBudgetParams configures a Delete call.
type DeleteBudgetParams struct {
	CategoryID int32
	StartDate  time.Time
}

// Delete removes a budget for a category in a given period.
func (s *BudgetsService) Delete(ctx context.Context, p DeleteBudgetParams) error {
	q := url.Values{}
	q.Set("category_id", strconv.FormatInt(int64(p.CategoryID), 10))
	q.Set("start_date", p.StartDate.Format("2006-01-02"))
	return s.client.do(ctx, "DELETE", "/budgets", q, nil, nil)
}
