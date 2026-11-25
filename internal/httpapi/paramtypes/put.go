package paramtypes

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input catalog.ParamTypeInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	v, err := h.store.Update(r.Context(), id, input)
	if err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	httpx.JSON(w, 200, v)
}
