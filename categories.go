package lunchmoney

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/Cidan/lunchmoney-go/internal/lmtypes"
)

// CategoriesService exposes the /categories resource.
type CategoriesService struct {
	client *Client
}

// ListCategoriesParams configures a List call.
type ListCategoriesParams struct {
	Format  *lmtypes.GetAllCategoriesParamsFormat
	IsGroup *bool
}

// CategoriesListResponse is the response for ListCategories.
type CategoriesListResponse struct {
	Categories []Category `json:"categories"`
}

// List returns all categories.
func (s *CategoriesService) List(ctx context.Context, p *ListCategoriesParams) (*CategoriesListResponse, error) {
	q := url.Values{}
	if p != nil {
		if p.Format != nil {
			q.Set("format", string(*p.Format))
		}
		if p.IsGroup != nil {
			q.Set("is_group", strconv.FormatBool(*p.IsGroup))
		}
	}
	var out CategoriesListResponse
	if err := s.client.do(ctx, "GET", "/categories", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single category by id.
func (s *CategoriesService) Get(ctx context.Context, id int32) (*Category, error) {
	var out Category
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/categories/%d", id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new category.
func (s *CategoriesService) Create(ctx context.Context, body CreateCategoryParams) (*Category, error) {
	var out Category
	if err := s.client.do(ctx, "POST", "/categories", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates an existing category.
func (s *CategoriesService) Update(ctx context.Context, id int32, body UpdateCategoryParams) (*Category, error) {
	var out Category
	if err := s.client.do(ctx, "PUT", fmt.Sprintf("/categories/%d", id), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteCategoryParams configures a Delete call.
type DeleteCategoryParams struct {
	Force bool
}

// Delete deletes a category. The optional Force flag forces deletion even if
// dependencies exist.
func (s *CategoriesService) Delete(ctx context.Context, id int32, p *DeleteCategoryParams) error {
	q := url.Values{}
	if p != nil && p.Force {
		q.Set("force", "true")
	}
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/categories/%d", id), q, nil, nil)
}
