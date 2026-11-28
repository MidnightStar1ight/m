package ho

import (
	"m/internal/httpapi/httpx"
	"m/internal/httpapi/opshttp"
	"m/internal/operations"
	"net/http"
)

func (h *Handler) ForSHD(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	f, ok := opshttp.Query(w, r, "ho", "shd_id", id)
	if !ok {
		return
	}
	v, err := h.store.ForSHD(r.Context(), id, f)
	opshttp.Reply(w, 200, v, err, h.Resource)
}
func (h *Handler) Assignments(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Assignments(r.Context(), id)
	opshttp.Reply(w, 200, v, err, "ho_assignment")
}
func assignmentIDs(w http.ResponseWriter, r *http.Request) (int32, int32, bool) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return 0, 0, false
	}
	role, ok := opshttp.ID(w, r, "role_id")
	return id, role, ok
}
func (h *Handler) Assignment(w http.ResponseWriter, r *http.Request) {
	id, role, ok := assignmentIDs(w, r)
	if !ok {
		return
	}
	v, err := h.store.Assignment(r.Context(), id, role)
	opshttp.Reply(w, 200, v, err, "ho_assignment")
}
func (h *Handler) SetActor(w http.ResponseWriter, r *http.Request) {
	id, role, ok := assignmentIDs(w, r)
	if !ok {
		return
	}
	var input operations.ActorInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		opshttp.Error(w, err, "ho_assignment")
		return
	}
	v, err := h.store.SetActor(r.Context(), id, role, input)
	opshttp.Reply(w, 200, v, err, "ho_assignment")
}
