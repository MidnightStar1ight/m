package specifications

import (
	"context"
	"encoding/json"
	"fmt"
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
	"strings"
	"unicode/utf8"
)

type Store interface {
	Specification(context.Context, int32) ([]catalog.SpecificationItem, error)
	ReplaceSpecification(context.Context, int32, catalog.SpecificationInput) ([]catalog.SpecificationItem, error)
	BOM(context.Context, int32) ([]catalog.BOMItem, error)
	Requirements(context.Context, int32, catalog.RequirementsInput) (catalog.Requirements, error)
	Modification(context.Context, int32, string) (catalog.Product, error)
	NewVersion(context.Context, int32, string) (catalog.Product, error)
	Freeze(context.Context, int32) (catalog.Product, error)
	Versions(context.Context, int32) ([]catalog.Product, error)
}
type Handler struct{ store Store }

func NewHandler(s Store) *Handler { return &Handler{store: s} }
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/products/{id}/specification", h.Specification)
	mux.HandleFunc("PUT /api/v1/products/{id}/specification", h.Replace)
	mux.HandleFunc("GET /api/v1/products/{id}/bom", h.BOM)
	mux.HandleFunc("GET /api/v1/products/{id}/requirements", h.Requirements)
	mux.HandleFunc("POST /api/v1/products/{id}/modifications", h.Modification)
	mux.HandleFunc("POST /api/v1/products/{id}/versions", h.NewVersion)
	mux.HandleFunc("GET /api/v1/products/{id}/versions", h.Versions)
	mux.HandleFunc("POST /api/v1/products/{id}/freeze", h.Freeze)
}
func reply(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		httpx.RepositoryError(w, err, "product")
		return
	}
	httpx.JSON(w, status, v)
}
func (h *Handler) Specification(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Specification(r.Context(), id)
	reply(w, 200, map[string]any{"data": v}, err)
}
func (h *Handler) Replace(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input catalog.SpecificationInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "product")
		return
	}
	v, err := h.store.ReplaceSpecification(r.Context(), id, input)
	reply(w, 200, map[string]any{"data": v}, err)
}
func (h *Handler) BOM(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.BOM(r.Context(), id)
	reply(w, 200, map[string]any{"data": v}, err)
}
func (h *Handler) Requirements(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	for key, values := range query {
		if len(values) != 1 || (key != "quantity" && key != "group_by" && key != "category_id" && key != "include_descendants") {
			httpx.Error(w, 400, "validation_error", "unknown or repeated query parameter")
			return
		}
	}
	input := catalog.RequirementsInput{Quantity: json.Number(query.Get("quantity")), GroupBy: "category"}
	if values, ok := query["group_by"]; ok {
		input.GroupBy = values[0]
	}
	if values, ok := query["category_id"]; ok {
		n, err := httpx.ParseID(values[0])
		if err != nil {
			httpx.Error(w, 400, "validation_error", err.Error())
			return
		}
		input.CategoryID = &n
	}
	var err error
	input.IncludeDescendants, err = httpx.BoolQuery(r, "include_descendants")
	if err != nil {
		httpx.Error(w, 400, "validation_error", err.Error())
		return
	}
	if err = input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "product")
		return
	}
	v, err := h.store.Requirements(r.Context(), id, input)
	reply(w, 200, v, err)
}
func (h *Handler) Modification(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 50 {
		httpx.Error(w, 400, "validation_error", "name must contain 1 to 50 characters")
		return
	}
	p, err := h.store.Modification(r.Context(), id, input.Name)
	created(w, p, err)
}
func (h *Handler) NewVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input struct {
		Description string `json:"change_description"`
	}
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" {
		httpx.Error(w, 400, "validation_error", "change_description is required")
		return
	}
	p, err := h.store.NewVersion(r.Context(), id, input.Description)
	created(w, p, err)
}
func created(w http.ResponseWriter, p catalog.Product, err error) {
	if err == nil {
		w.Header().Set("Location", fmt.Sprintf("/api/v1/products/%d", p.ID))
	}
	reply(w, 201, p, err)
}
func (h *Handler) Versions(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Versions(r.Context(), id)
	reply(w, 200, map[string]any{"data": v}, err)
}
func (h *Handler) Freeze(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Freeze(r.Context(), id)
	reply(w, 200, v, err)
}
