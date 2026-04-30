package lunchmoney_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

const tagFixture = `{"id":42,"name":"Trip","description":"","updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","text_color":"333","background_color":"FFE7D4","archived":false,"archived_at":null}`

func TestTagsService_List(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tags":[` + tagFixture + `]}`))
	})
	resp, err := c.Tags.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertReq(t, r, "GET", "/tags", "")
	if len(resp.Tags) != 1 || resp.Tags[0].Name != "Trip" {
		t.Fatalf("unexpected: %+v", resp)
	}
}

func TestTagsService_Create(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(tagFixture))
	})
	desc := "trip-related"
	tag, err := c.Tags.Create(context.Background(), lunchmoney.CreateTagParams{Name: "Trip", Description: &desc})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertReq(t, r, "POST", "/tags", "")
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body: %v (%s)", err, r.body)
	}
	if body["name"] != "Trip" || body["description"] != "trip-related" {
		t.Errorf("body = %v", body)
	}
	if tag.Id != 42 {
		t.Errorf("Id = %d", tag.Id)
	}
}

func TestTagsService_Get(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(tagFixture))
	})
	tag, err := c.Tags.Get(context.Background(), 42)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/tags/42", "")
	if tag.Name != "Trip" {
		t.Errorf("Name = %q", tag.Name)
	}
}

func TestTagsService_Update(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(tagFixture))
	})
	rename := "Trip2"
	if _, err := c.Tags.Update(context.Background(), 42, lunchmoney.UpdateTagParams{Name: &rename}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertReq(t, r, "PUT", "/tags/42", "")
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body: %v (%s)", err, r.body)
	}
	if body["name"] != "Trip2" {
		t.Errorf("body name = %v", body["name"])
	}
}

func TestTagsService_Delete(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		p     *lunchmoney.DeleteTagParams
		wantQ string
	}{
		{"nil", nil, ""},
		{"force", &lunchmoney.DeleteTagParams{Force: true}, "force=true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
			if err := c.Tags.Delete(context.Background(), 8, tc.p); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			assertReq(t, r, "DELETE", "/tags/8", tc.wantQ)
		})
	}
}
