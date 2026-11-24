package categories

// Handler serves categories endpoints.
type Handler struct {
	store    Store
	products ProductLister
}

func NewHandler(store Store, products ProductLister) *Handler {
	return &Handler{store: store, products: products}
}
