package paramtypes

import (
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.List(r.Context())
	if err != nil {
		httpx.RepositoryError(w, err, "param_type")
		return
	}
	httpx.JSON(w, 200, v)
}
