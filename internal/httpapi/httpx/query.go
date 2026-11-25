package httpx

import (
	"fmt"
	"net/http"
)

func OptionalID(r *http.Request, key string) (*int32, error) {
	raw, ok := r.URL.Query()[key]
	if !ok {
		return nil, nil
	}
	if len(raw) != 1 {
		return nil, fmt.Errorf("%s must be a single positive integer", key)
	}
	id, err := ParseID(raw[0])
	if err != nil {
		return nil, err
	}
	return &id, nil
}
func OptionalBool(r *http.Request, key string) (*bool, error) {
	if _, ok := r.URL.Query()[key]; !ok {
		return nil, nil
	}
	v, err := BoolQuery(r, key)
	if err != nil {
		return nil, err
	}
	return &v, nil
}
