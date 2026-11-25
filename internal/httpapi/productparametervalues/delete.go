package productparametervalues

import (
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	if err := h.store.Delete(r.Context(), id); err != nil {
		httpx.RepositoryError(w, err, "product_parameter_value")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
