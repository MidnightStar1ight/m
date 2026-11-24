package catalog

// EnumInput contains the writable fields of an enumeration.
type EnumInput struct {
	Name      string  `json:"name"`
	ShortName *string `json:"short_name"`
	UnitID    *int32  `json:"ei_id"`
	ParentID  *int32  `json:"parent_id"`
	SortOrder *int32  `json:"sort_order"`
	EnumType  string  `json:"enum_type"`
}

type Enum struct {
	ID int32 `json:"id"`
	EnumInput
}

type EnumNode struct {
	Enum
	Children []*EnumNode `json:"children"`
	Depth    int         `json:"depth"`
}

// EnumValueInput deliberately excludes the read-only times_selected counter.
type EnumValueInput struct {
	Name        string   `json:"name"`
	EnumID      *int32   `json:"enum_id"`
	UnitID      *int32   `json:"ei_id"`
	StringValue *string  `json:"string_value"`
	ImageValue  *string  `json:"image_value"`
	IntValue    *int32   `json:"int_value"`
	FloatValue  *float64 `json:"float_value"`
	SortOrder   *int32   `json:"sort_order"`
}

type EnumValue struct {
	ID int32 `json:"id"`
	EnumValueInput
	TimesSelected int32 `json:"times_selected"`
}
