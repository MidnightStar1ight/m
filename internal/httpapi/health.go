package httpapi

import "net/http"

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		jsonError(w, http.StatusServiceUnavailable, "database_unavailable", err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ready"})
}
