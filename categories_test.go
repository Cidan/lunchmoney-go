package lunchmoney_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	lunchmoney "github.com/Cidan/lunchmoney-go"
)

func newCategoryServer(t *testing.T, h http.HandlerFunc) (*lunchmoney.Client, *recorder) {
	t.Helper()
	r := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.capture(req)
		h(w, req)
	}))
	t.Cleanup(srv.Close)
	c, err := lunchmoney.NewClient(lunchmoney.WithBaseURL(srv.URL), lunchmoney.WithStaticToken("static-token-1234"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, r
}

// recorder captures the most recent HTTP request observed by a test
// server so assertions can be made on method, path, query, headers, body.
type recorder struct {
	method string
	path   string
	query  string
	auth   string
	ua     string
	body   []byte
}

func (r *recorder) capture(req *http.Request) {
	r.method = req.Method
	r.path = req.URL.Path
	r.query = req.URL.RawQuery
	r.auth = req.Header.Get("Authorization")
	r.ua = req.Header.Get("User-Agent")
	if req.Body != nil {
		r.body, _ = io.ReadAll(req.Body)
		_ = req.Body.Close()
	}
}

func TestCategoriesService_List_Variants(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		params   *lunchmoney.ListCategoriesParams
		wantQ    string
	}{
		{"nil", nil, ""},
		{"format-nested", &lunchmoney.ListCategoriesParams{Format: ptr(lunchmoney.CategoriesFormatNested)}, "format=nested"},
		{"format-flattened", &lunchmoney.ListCategoriesParams{Format: ptr(lunchmoney.CategoriesFormatFlattened)}, "format=flattened"},
		{"is-group-true", &lunchmoney.ListCategoriesParams{IsGroup: boolPtr(true)}, "is_group=true"},
		{"is-group-false", &lunchmoney.ListCategoriesParams{IsGroup: boolPtr(false)}, "is_group=false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"categories":[]}`))
			})
			if _, err := c.Categories.List(context.Background(), tc.params); err != nil {
				t.Fatalf("List: %v", err)
			}
			assertReq(t, r, "GET", "/categories", tc.wantQ)
		})
	}
}

func TestCategoriesService_Get(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":12,"name":"Food","is_income":false,"exclude_from_budget":false,"exclude_from_totals":false,"updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","is_group":false,"order":1,"collapsed":false,"archived":false,"group_id":null,"archived_at":null}`))
	})
	cat, err := c.Categories.Get(context.Background(), 12)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertReq(t, r, "GET", "/categories/12", "")
	if cat.Id != 12 || cat.Name != "Food" {
		t.Fatalf("got %+v", cat)
	}
}

func TestCategoriesService_Create(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":99,"name":"New","is_income":false,"exclude_from_budget":false,"exclude_from_totals":false,"updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","is_group":false,"order":1,"collapsed":false,"archived":false,"group_id":null,"archived_at":null}`))
	})
	cat, err := c.Categories.Create(context.Background(), lunchmoney.CreateCategoryParams{Name: "New"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertReq(t, r, "POST", "/categories", "")
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body: %v (%s)", err, r.body)
	}
	if body["name"] != "New" {
		t.Errorf("body name = %v, want New", body["name"])
	}
	if cat.Id != 99 {
		t.Errorf("Id = %d, want 99", cat.Id)
	}
}

func TestCategoriesService_Update(t *testing.T) {
	t.Parallel()
	c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":7,"name":"Renamed","is_income":false,"exclude_from_budget":false,"exclude_from_totals":false,"updated_at":"2025-01-01T00:00:00Z","created_at":"2025-01-01T00:00:00Z","is_group":false,"order":1,"collapsed":false,"archived":false,"group_id":null,"archived_at":null}`))
	})
	rename := "Renamed"
	cat, err := c.Categories.Update(context.Background(), 7, lunchmoney.UpdateCategoryParams{Name: &rename})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertReq(t, r, "PUT", "/categories/7", "")
	if cat.Name != "Renamed" {
		t.Errorf("Name = %q", cat.Name)
	}
}

func TestCategoriesService_Delete(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		p     *lunchmoney.DeleteCategoryParams
		wantQ string
	}{
		{"nil", nil, ""},
		{"no-force", &lunchmoney.DeleteCategoryParams{}, ""},
		{"force", &lunchmoney.DeleteCategoryParams{Force: true}, "force=true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, r := newCategoryServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
			if err := c.Categories.Delete(context.Background(), 5, tc.p); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			assertReq(t, r, "DELETE", "/categories/5", tc.wantQ)
		})
	}
}

// shared helpers ----------------------------------------------------------

func assertReq(t *testing.T, r *recorder, method, path, wantQ string) {
	t.Helper()
	if r.method != method {
		t.Errorf("method = %q, want %q", r.method, method)
	}
	if r.path != path {
		t.Errorf("path = %q, want %q", r.path, path)
	}
	if r.query != wantQ {
		t.Errorf("query = %q, want %q", r.query, wantQ)
	}
	if r.auth != "Bearer static-token-1234" {
		t.Errorf("auth = %q", r.auth)
	}
	if r.ua != lunchmoney.DefaultUserAgent {
		t.Errorf("user-agent = %q", r.ua)
	}
}

func boolPtr(b bool) *bool { return ptr(b) }
func ptr[T any](v T) *T    { return &v }
