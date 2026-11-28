package opshttp

import (
	"m/internal/httpapi/httpx"
	"m/internal/operations"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func ID(w http.ResponseWriter, r *http.Request, key string) (int32, bool) {
	n, err := strconv.ParseInt(r.PathValue(key), 10, 32)
	if err != nil || n <= 0 {
		httpx.Error(w, 400, "invalid_id", key+" must be a positive integer")
		return 0, false
	}
	return int32(n), true
}

// Query rejects unsupported/repeated filters. Nested routes supply their fixed ID.
func Query(w http.ResponseWriter, r *http.Request, kind, fixed string, id int32) (operations.Filter, bool) {
	f := operations.Filter{}
	q := r.URL.Query()
	allowed := map[string]bool{"page": true, "limit": true, "category_id": true, "search": true}
	if kind != "role" {
		allowed["include_descendants"] = true
	}
	if kind == "ho" {
		for _, k := range []string{"date_from", "date_to", "shd_id", "role_id"} {
			allowed[k] = true
		}
	}
	for key, values := range q {
		if !allowed[key] || len(values) != 1 || key == fixed {
			httpx.Error(w, 400, "invalid_query", "unsupported, repeated or path-defined query parameter: "+key)
			return f, false
		}
	}
	for _, key := range []string{"page", "limit"} {
		if values, ok := q[key]; ok {
			n, err := strconv.Atoi(values[0])
			if err != nil || n < 1 {
				httpx.Error(w, 400, "invalid_pagination", key+" must be a positive integer")
				return f, false
			}
		}
	}
	var err error
	f.Limit, f.Offset, err = httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, 400, "invalid_pagination", err.Error())
		return f, false
	}
	for key, dest := range map[string]**int32{"category_id": &f.CategoryID, "shd_id": &f.SHDID, "role_id": &f.RoleID} {
		if values, ok := q[key]; ok {
			n, e := strconv.ParseInt(values[0], 10, 32)
			if e != nil || n <= 0 {
				httpx.Error(w, 400, "invalid_query", key+" must be positive")
				return f, false
			}
			v := int32(n)
			*dest = &v
		}
	}
	if fixed == "category_id" {
		f.CategoryID = &id
	}
	if fixed == "shd_id" {
		f.SHDID = &id
	}
	f.IncludeDescendants, err = httpx.BoolQuery(r, "include_descendants")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return f, false
	}
	for key, dest := range map[string]**time.Time{"date_from": &f.DateFrom, "date_to": &f.DateTo} {
		if values, ok := q[key]; ok {
			v, e := time.Parse(time.RFC3339, values[0])
			if e != nil || v.Year() < 1 {
				httpx.Error(w, 400, "invalid_query", key+" must be RFC 3339 with timezone")
				return f, false
			}
			*dest = &v
		}
	}
	f.Search = strings.TrimSpace(q.Get("search"))
	if err := f.Validate(); err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return f, false
	}
	return f, true
}
