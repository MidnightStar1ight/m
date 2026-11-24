package httpapi

import "net/http"

// Handler dispatches requests to the endpoint groups.
type Handler struct{ router http.Handler }

func NewHandler(deps Dependencies) *Handler { return &Handler{router: routes(deps)} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.router.ServeHTTP(w, r) }
