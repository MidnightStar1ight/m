package catalog

type ParamTypePatch struct {
	Name          PatchField[string] `json:"name"`
	ShortName     PatchField[string] `json:"short_name"`
	UnitID        PatchField[int32]  `json:"ei_id"`
	ParentID      PatchField[int32]  `json:"parent_id"`
	SortOrder     PatchField[int32]  `json:"sort_order"`
	ParameterType PatchField[string] `json:"parameter_type"`
}

func (p ParamTypePatch) Apply(v ParamTypeInput) (ParamTypeInput, error) {
	if !p.Name.Present && !p.ShortName.Present && !p.UnitID.Present && !p.ParentID.Present && !p.SortOrder.Present && !p.ParameterType.Present {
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
	if p.ParameterType.Present {
		if p.ParameterType.Value == nil {
			return v, invalid("parameter_type cannot be null")
		}
		v.ParameterType = *p.ParameterType.Value
	}
	return v, nil
}
func (p ParamTypePatch) Validate() error {
	v, err := p.Apply(ParamTypeInput{Name: "valid", ParameterType: "int"})
	if err != nil {
		return err
	}
	return v.Validate()
}
