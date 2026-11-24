package httpapi

import (
	"net/http"

	"m/internal/catalog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	products   *catalog.ProductRepository
	categories *catalog.CategoryRepository
	units      *catalog.UnitRepository
	db         *pgxpool.Pool
	router     http.Handler
}

func NewHandler(p *catalog.ProductRepository, c *catalog.CategoryRepository, u *catalog.UnitRepository, db *pgxpool.Pool) *Handler {
	h := &Handler{products: p, categories: c, units: u, db: db}
	h.router = h.routes()
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.router.ServeHTTP(w, r)
}
