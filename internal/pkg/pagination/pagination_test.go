package pagination

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseDefaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	query, err := Parse(req, map[string]struct{}{"created_at": {}, "name": {}}, "created_at")
	if err != nil {
		t.Fatal(err)
	}
	if query.Page != 1 || query.Limit != 20 || query.Offset != 0 || query.Sort != "created_at" || query.Asc {
		t.Fatalf("query = %+v", query)
	}
	meta := Meta(query, 45)
	if meta.TotalPages != 3 || meta.Total != 45 {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestParseRejectsInvalidValues(t *testing.T) {
	allowed := map[string]struct{}{"name": {}}
	cases := []string{
		"/users?page=0",
		"/users?limit=101",
		"/users?sort=email",
		"/users?order=sideways",
		"/users?page=nope",
	}
	for _, raw := range cases {
		req := httptest.NewRequest(http.MethodGet, raw, nil)
		if _, err := Parse(req, allowed, "name"); err == nil {
			t.Fatalf("expected error for %s", raw)
		}
	}
}
