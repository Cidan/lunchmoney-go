package lunchmoney

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// RecurringItemsService exposes the /recurring_items resource.
type RecurringItemsService struct {
	client *Client
}

// ListRecurringParams configures a List call.
type ListRecurringParams struct {
	StartDate        *time.Time
	EndDate          *time.Time
	IncludeSuggested *bool
}

// RecurringListResponse is the response for List.
type RecurringListResponse struct {
	RecurringItems []Recurring `json:"recurring_items"`
}

// List returns all recurring items.
func (s *RecurringItemsService) List(ctx context.Context, p *ListRecurringParams) (*RecurringListResponse, error) {
	q := url.Values{}
	if p != nil {
		if p.StartDate != nil {
			q.Set("start_date", p.StartDate.Format("2006-01-02"))
		}
		if p.EndDate != nil {
			q.Set("end_date", p.EndDate.Format("2006-01-02"))
		}
		if p.IncludeSuggested != nil {
			q.Set("include_suggested", strconv.FormatBool(*p.IncludeSuggested))
		}
	}
	var out RecurringListResponse
	if err := s.client.do(ctx, "GET", "/recurring_items", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRecurringParams configures a Get call.
type GetRecurringParams struct {
	StartDate *time.Time
	EndDate   *time.Time
}

// Get returns a single recurring item by id.
func (s *RecurringItemsService) Get(ctx context.Context, id int32, p *GetRecurringParams) (*Recurring, error) {
	q := url.Values{}
	if p != nil {
		if p.StartDate != nil {
			q.Set("start_date", p.StartDate.Format("2006-01-02"))
		}
		if p.EndDate != nil {
			q.Set("end_date", p.EndDate.Format("2006-01-02"))
		}
	}
	var out Recurring
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/recurring_items/%d", id), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
