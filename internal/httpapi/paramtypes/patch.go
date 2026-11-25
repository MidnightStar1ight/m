package paramtypes

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input catalog.ParamTypePatch
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	v, err := h.store.Patch(r.Context(), id, input)
	if err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	httpx.JSON(w, 200, v)
}
