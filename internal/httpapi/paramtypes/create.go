package paramtypes

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input catalog.ParamTypeInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	v, err := h.store.Create(r.Context(), input)
	if err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	httpx.JSON(w, 201, v)
}
