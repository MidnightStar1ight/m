package catalog

type Product struct {
	ID          int32  `json:"id"`
	Name        string `json:"name"`
	ShortName   string `json:"short_name,omitempty"`
	Description string `json:"description,omitempty"`
	CategoryID  *int32 `json:"category_id,omitempty"`
}

type Category struct {
	ID        int32  `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name,omitempty"`
	UnitID    *int32 `json:"ei_id,omitempty"`
	ParentID  *int32 `json:"parent_id,omitempty"`
	SortOrder *int32 `json:"sort_order,omitempty"`
}

type Unit struct {
	ID        int32  `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name,omitempty"`
}

type CategoryNode struct {
	Category
	Products []Product       `json:"products,omitempty"`
	Children []*CategoryNode `json:"children,omitempty"`
	Depth    int             `json:"depth,omitempty"`
}

type CategoryCycle struct {
	StartID int32   `json:"start_id"`
	Path    []int32 `json:"path"`
}
