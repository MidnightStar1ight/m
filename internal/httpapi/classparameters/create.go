package classparameters

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input catalog.ClassParameterInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "class_parameter")
		return
	}
	v, err := h.store.Create(r.Context(), input)
	if err != nil {
		httpx.RepositoryError(w, err, "class_parameter")
		return
	}
	httpx.JSON(w, 201, v)
}
