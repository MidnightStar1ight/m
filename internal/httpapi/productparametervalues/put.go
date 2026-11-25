package productparametervalues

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
	var input catalog.ProductParameterValueInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "product_parameter_value")
		return
	}
	v, err := h.store.Update(r.Context(), id, input)
	if err != nil {
		httpx.RepositoryError(w, err, "product_parameter_value")
		return
	}
	httpx.JSON(w, 200, v)
}
