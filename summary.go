package lunchmoney

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// SummaryService exposes the /summary endpoint.
type SummaryService struct {
	client *Client
}

// SummaryParams configures a Get call against /summary.
type SummaryParams struct {
	// StartDate is the start of the period (required).
	StartDate time.Time
	// EndDate is the end of the period (required).
	EndDate time.Time

	IncludeExcludeFromBudgets bool
	IncludeOccurrences        bool
	IncludePastBudgetDates    bool
	IncludeTotals             bool
	IncludeRolloverPool       bool
}

// Get returns a summary of the user's budget for the supplied period.
func (s *SummaryService) Get(ctx context.Context, p SummaryParams) (*Summary, error) {
	if p.StartDate.IsZero() || p.EndDate.IsZero() {
		return nil, fmt.Errorf("lunchmoney: SummaryParams.StartDate and EndDate are required")
	}
	q := url.Values{}
	q.Set("start_date", p.StartDate.Format("2006-01-02"))
	q.Set("end_date", p.EndDate.Format("2006-01-02"))
	if p.IncludeExcludeFromBudgets {
		q.Set("include_exclude_from_budgets", strconv.FormatBool(p.IncludeExcludeFromBudgets))
	}
	if p.IncludeOccurrences {
		q.Set("include_occurrences", strconv.FormatBool(p.IncludeOccurrences))
	}
	if p.IncludePastBudgetDates {
		q.Set("include_past_budget_dates", strconv.FormatBool(p.IncludePastBudgetDates))
	}
	if p.IncludeTotals {
		q.Set("include_totals", strconv.FormatBool(p.IncludeTotals))
	}
	if p.IncludeRolloverPool {
		q.Set("include_rollover_pool", strconv.FormatBool(p.IncludeRolloverPool))
	}

	var out Summary
	if err := s.client.do(ctx, "GET", "/summary", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
