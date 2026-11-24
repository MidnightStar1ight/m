package httpx

import (
	"fmt"
	"net/http"
	"strconv"
)

func ParseID(s string) (int32, error) {
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("id must be a positive integer")
	}
	return int32(v), nil
}

func PathID(w http.ResponseWriter, r *http.Request) (int32, bool) {
	id, err := ParseID(r.PathValue("id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid_id", err.Error())
		return 0, false
	}
	return id, true
}

func Pagination(r *http.Request) (int, int, error) {
	limit, offset := 20, 0
	if s := r.URL.Query().Get("limit"); s != "" {
		value, err := strconv.Atoi(s)
		if err != nil || value < 1 || value > 100 {
			return 0, 0, fmt.Errorf("limit must be between 1 and 100")
		}
		limit = value
	}
	if s := r.URL.Query().Get("page"); s != "" {
		value, err := strconv.Atoi(s)
		if err != nil || value < 1 {
			return 0, 0, fmt.Errorf("page must be positive")
		}
		if value-1 > int(^uint(0)>>1)/limit {
			return 0, 0, fmt.Errorf("page is too large")
		}
		offset = (value - 1) * limit
	}
	return limit, offset, nil
}
