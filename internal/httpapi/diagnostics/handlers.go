package diagnostics

import (
	"net/http"

	"m/internal/httpapi/httpx"
)

func (h *Handler) CategoryCycles(w http.ResponseWriter, r *http.Request) {
	cycles, err := h.store.Cycles(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"has_cycles": len(cycles) > 0, "cycles": cycles})
}
