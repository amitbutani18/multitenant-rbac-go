// Package pagination parses list query parameters.
package pagination

import (
	"net/http"
	"strconv"

	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/response"
)

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
)

type Query struct {
	Page   int
	Limit  int
	Offset int32
	Sort   string
	Asc    bool
	Search string
	Status string
	Action string
	Target string
}

func Parse(r *http.Request, allowed map[string]struct{}, defaultSort string) (Query, error) {
	values := r.URL.Query()
	page, err := positive("page", values.Get("page"), defaultPage)
	if err != nil {
		return Query{}, err
	}
	limit, err := positive("limit", values.Get("limit"), defaultLimit)
	if err != nil {
		return Query{}, err
	}
	if limit > maxLimit {
		return Query{}, apperrors.Validation("limit must be between 1 and 100")
	}

	sort := values.Get("sort")
	if sort == "" {
		sort = defaultSort
	}
	if _, ok := allowed[sort]; !ok {
		return Query{}, apperrors.Validation("sort is not supported")
	}

	order := values.Get("order")
	if order == "" {
		order = "desc"
	}
	if order != "asc" && order != "desc" {
		return Query{}, apperrors.Validation("order must be asc or desc")
	}

	return Query{
		Page:   page,
		Limit:  limit,
		Offset: int32((page - 1) * limit),
		Sort:   sort,
		Asc:    order == "asc",
		Search: values.Get("q"),
		Status: values.Get("status"),
		Action: values.Get("action"),
		Target: values.Get("target_type"),
	}, nil
}

func Meta(q Query, total int64) response.PageMeta {
	pages := 0
	if q.Limit > 0 && total > 0 {
		pages = int((total + int64(q.Limit) - 1) / int64(q.Limit))
	}
	return response.PageMeta{Page: q.Page, Limit: q.Limit, Total: total, TotalPages: pages}
}

// Optional returns nil for a blank filter so SQL can skip it.
func Optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func positive(name, raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 0, apperrors.Validation(name + " must be a positive integer")
	}
	return value, nil
}
