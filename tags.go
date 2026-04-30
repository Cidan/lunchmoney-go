package lunchmoney

import (
	"context"
	"fmt"
	"net/url"
)

// TagsService exposes the /tags resource.
type TagsService struct {
	client *Client
}

// TagsListResponse is the response for List.
type TagsListResponse struct {
	Tags []Tag `json:"tags"`
}

// List returns all tags.
func (s *TagsService) List(ctx context.Context) (*TagsListResponse, error) {
	var out TagsListResponse
	if err := s.client.do(ctx, "GET", "/tags", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single tag by id.
func (s *TagsService) Get(ctx context.Context, id int32) (*Tag, error) {
	var out Tag
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/tags/%d", id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new tag.
func (s *TagsService) Create(ctx context.Context, body CreateTagParams) (*Tag, error) {
	var out Tag
	if err := s.client.do(ctx, "POST", "/tags", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates an existing tag.
func (s *TagsService) Update(ctx context.Context, id int32, body UpdateTagParams) (*Tag, error) {
	var out Tag
	if err := s.client.do(ctx, "PUT", fmt.Sprintf("/tags/%d", id), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteTagParams configures a Delete call.
type DeleteTagParams struct {
	Force bool
}

// Delete deletes a tag.
func (s *TagsService) Delete(ctx context.Context, id int32, p *DeleteTagParams) error {
	q := url.Values{}
	if p != nil && p.Force {
		q.Set("force", "true")
	}
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/tags/%d", id), q, nil, nil)
}
