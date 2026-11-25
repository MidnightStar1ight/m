package catalog

type ClassParameterPatch struct {
	Name        PatchField[string]  `json:"name"`
	ShortName   PatchField[string]  `json:"short_name"`
	UnitID      PatchField[int32]   `json:"ei_id"`
	ParentID    PatchField[int32]   `json:"parent_id"`
	SortOrder   PatchField[int32]   `json:"sort_order"`
	MinValue    PatchField[float64] `json:"min_value"`
	MaxValue    PatchField[float64] `json:"max_value"`
	IsRequired  PatchField[bool]    `json:"is_required"`
	ParameterID PatchField[int32]   `json:"parameter_id"`
	CategoryID  PatchField[int32]   `json:"category_id"`
	EnumID      PatchField[int32]   `json:"enum_id"`
}

func (p ClassParameterPatch) Apply(v ClassParameterInput) (ClassParameterInput, error) {
	if !p.Name.Present && !p.ShortName.Present && !p.UnitID.Present && !p.ParentID.Present && !p.SortOrder.Present && !p.MinValue.Present && !p.MaxValue.Present && !p.IsRequired.Present && !p.ParameterID.Present && !p.CategoryID.Present && !p.EnumID.Present {
		return v, invalid("patch must contain at least one writable field")
	}
	if p.Name.Present {
		if p.Name.Value == nil {
			return v, invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	if p.ShortName.Present {
		v.ShortName = p.ShortName.Value
	}
	if p.UnitID.Present {
		v.UnitID = p.UnitID.Value
	}
	if p.ParentID.Present {
		v.ParentID = p.ParentID.Value
	}
	if p.SortOrder.Present {
		v.SortOrder = p.SortOrder.Value
	}
	if p.MinValue.Present {
		v.MinValue = p.MinValue.Value
	}
	if p.MaxValue.Present {
		v.MaxValue = p.MaxValue.Value
	}
	if p.IsRequired.Present {
		if p.IsRequired.Value == nil {
			return v, invalid("is_required cannot be null")
		}
		v.IsRequired = *p.IsRequired.Value
	}
	if p.ParameterID.Present {
		if p.ParameterID.Value == nil {
			return v, invalid("parameter_id cannot be null")
		}
		v.ParameterID = p.ParameterID.Value
	}
	if p.CategoryID.Present {
		if p.CategoryID.Value == nil {
			return v, invalid("category_id cannot be null")
		}
		v.CategoryID = p.CategoryID.Value
	}
	if p.EnumID.Present {
		v.EnumID = p.EnumID.Value
	}
	return v, nil
}
func (p ClassParameterPatch) Validate() error {
	id := int32(1)
	v, err := p.Apply(ClassParameterInput{Name: "valid", ParameterID: &id, CategoryID: &id})
	if err != nil {
		return err
	}
	return v.Validate()
}
