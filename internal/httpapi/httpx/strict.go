package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"m/internal/catalog"
)

// DecodeObject accepts exactly one JSON object and rejects unknown/read-only fields.
func DecodeObject(w http.ResponseWriter, r *http.Request, value any) bool {
	dec := json.NewDecoder(r.Body)
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		Error(w, 400, "invalid_json", err.Error())
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		Error(w, 400, "invalid_json", "body must contain exactly one JSON object")
		return false
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		Error(w, 400, "invalid_json", "body must be a JSON object")
		return false
	}
	dec = json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(value); err != nil {
		Error(w, 400, "invalid_json", err.Error())
		return false
	}
	return true
}

func BoolQuery(r *http.Request, key string) (bool, error) {
	values, ok := r.URL.Query()[key]
	if !ok {
		return false, nil
	}
	if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return strconv.ParseBool(values[0])
}

func RepositoryError(w http.ResponseWriter, err error, resource string) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		Error(w, 404, resource+"_not_found", "resource not found")
	case errors.Is(err, catalog.ErrConflict):
		Error(w, 409, resource+"_conflict", err.Error())
	case errors.Is(err, catalog.ErrInvalid):
		Error(w, 400, "validation_error", err.Error())
	default:
		Error(w, 500, "internal_error", "internal server error")
	}
}
