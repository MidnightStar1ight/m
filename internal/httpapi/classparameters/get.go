package classparameters

import (
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Get(r.Context(), id)
	if err != nil {
		httpx.RepositoryError(w, err, "class_parameter")
		return
	}
	httpx.JSON(w, 200, v)
}
