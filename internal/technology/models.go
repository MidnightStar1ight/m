package technology

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Field[T any] struct {
	Present bool
	Value   *T
}

func (f *Field[T]) UnmarshalJSON(b []byte) error {
	f.Present = true
	return json.Unmarshal(b, &f.Value)
}
func invalid(s string) error { return fmt.Errorf("%w: %s", ErrInvalid, s) }

type CategoryInput struct {
	Name      string  `json:"name"`
	ShortName *string `json:"short_name"`
	ParentID  *int32  `json:"parent_id"`
}
type Category struct {
	ID int32 `json:"id"`
	CategoryInput
}
type CategoryNode struct {
	Category
	Children []*CategoryNode `json:"children"`
	Depth    int             `json:"depth"`
}

func (v CategoryInput) Validate() error {
	if strings.TrimSpace(v.Name) == "" || utf8.RuneCountInString(v.Name) > 100 {
		return invalid("name must contain 1–100 characters")
	}
	if v.ShortName != nil && utf8.RuneCountInString(*v.ShortName) > 20 {
		return invalid("short_name must contain at most 20 characters")
	}
	if v.ParentID != nil && *v.ParentID <= 0 {
		return invalid("parent_id must be positive or null")
	}
	return nil
}

type CategoryPatch struct {
	Name      Field[string] `json:"name"`
	ShortName Field[string] `json:"short_name"`
	ParentID  Field[int32]  `json:"parent_id"`
}

func (p CategoryPatch) Validate() error {
	if !p.Name.Present && !p.ShortName.Present && !p.ParentID.Present {
		return invalid("patch must contain a writable field")
	}
	v := CategoryInput{Name: "valid", ShortName: p.ShortName.Value, ParentID: p.ParentID.Value}
	if p.Name.Present {
		if p.Name.Value == nil {
			return invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	return v.Validate()
}

type GRCInput struct {
	CategoryID int32 `json:"category_id"`
	SHDID      int32 `json:"shd_id"`
}
type GRC struct {
	ID int32 `json:"id"`
	GRCInput
}

func (v GRCInput) Validate() error {
	if v.CategoryID <= 0 || v.SHDID <= 0 {
		return invalid("category_id and shd_id must be positive")
	}
	return nil
}

type GRCPatch struct {
	CategoryID Field[int32] `json:"category_id"`
	SHDID      Field[int32] `json:"shd_id"`
}

func (p GRCPatch) Validate() error {
	if !p.CategoryID.Present && !p.SHDID.Present {
		return invalid("patch must contain a writable field")
	}
	for _, f := range []Field[int32]{p.CategoryID, p.SHDID} {
		if f.Present && (f.Value == nil || *f.Value <= 0) {
			return invalid("IDs must be positive and cannot be null")
		}
	}
	return nil
}

type Filter struct {
	CategoryID, SHDID *int32
	Limit, Offset     int
}

func (f Filter) Validate() error {
	if f.Limit < 1 || f.Limit > 100 || f.Offset < 0 {
		return invalid("invalid pagination")
	}
	for _, id := range []*int32{f.CategoryID, f.SHDID} {
		if id != nil && *id <= 0 {
			return invalid("filter IDs must be positive")
		}
	}
	return nil
}

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}
type Page[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}
