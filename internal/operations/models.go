package operations

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type Field[T any] struct {
	Present bool
	Value   *T
}

func (f *Field[T]) UnmarshalJSON(data []byte) error {
	f.Present = true
	return json.Unmarshal(data, &f.Value)
}

type CategoryInput struct {
	Name     string `json:"name"`
	ParentID *int32 `json:"parent_id"`
}
type Category struct {
	ID int32 `json:"id"`
	CategoryInput
}

func (v CategoryInput) Validate() error {
	if strings.TrimSpace(v.Name) == "" || utf8.RuneCountInString(v.Name) > 100 {
		return invalid("name must contain 1–100 characters")
	}
	if v.ParentID != nil && *v.ParentID <= 0 {
		return invalid("parent_id must be positive or null")
	}

	return nil
}

type CategoryPatch struct {
	Name     Field[string] `json:"name"`
	ParentID Field[int32]  `json:"parent_id"`
}

func (p CategoryPatch) Validate() error {
	if !p.Name.Present && !p.ParentID.Present {
		return invalid("patch must contain a writable field")
	}
	v := CategoryInput{Name: "valid"}
	if p.Name.Present {
		if p.Name.Value == nil {
			return invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	if p.ParentID.Present {
		v.ParentID = p.ParentID.Value
	}
	return v.Validate()
}

type HOInput struct {
	CategoryID    int32     `json:"category_id"`
	Name          string    `json:"name"`
	OperationDate time.Time `json:"operation_date"`
}
type HO struct {
	ID int32 `json:"id"`
	HOInput
}

func (v HOInput) Validate() error {
	if strings.TrimSpace(v.Name) == "" || utf8.RuneCountInString(v.Name) > 100 {
		return invalid("name must contain 1–100 characters")
	}
	if v.CategoryID <= 0 {
		return invalid("category_id must be positive")
	}
	if v.OperationDate.IsZero() || v.OperationDate.Year() < 1 || v.OperationDate.Year() > 9999 {
		return invalid("operation_date must be a valid RFC 3339 timestamp")
	}
	return nil
}

type HOPatch struct {
	CategoryID    Field[int32]     `json:"category_id"`
	Name          Field[string]    `json:"name"`
	OperationDate Field[time.Time] `json:"operation_date"`
}

func (p HOPatch) Validate() error {
	if !p.CategoryID.Present && !p.Name.Present && !p.OperationDate.Present {
		return invalid("patch must contain a writable field")
	}
	v := HOInput{Name: "valid", CategoryID: 1, OperationDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	if p.CategoryID.Present {
		if p.CategoryID.Value == nil {
			return invalid("category_id cannot be null")
		}
		v.CategoryID = *p.CategoryID.Value
	}
	if p.Name.Present {
		if p.Name.Value == nil {
			return invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	if p.OperationDate.Present {
		if p.OperationDate.Value == nil {
			return invalid("operation_date cannot be null")
		}
		v.OperationDate = *p.OperationDate.Value
	}
	return v.Validate()
}

type SHDInput struct {
	CategoryID int32  `json:"category_id"`
	Name       string `json:"name"`
}
type SHD struct {
	ID int32 `json:"id"`
	SHDInput
}

func (v SHDInput) Validate() error {
	if strings.TrimSpace(v.Name) == "" || utf8.RuneCountInString(v.Name) > 200 {
		return invalid("name must contain 1–200 characters")
	}
	if v.CategoryID <= 0 {
		return invalid("category_id must be positive")
	}

	return nil
}

type SHDPatch struct {
	CategoryID Field[int32]  `json:"category_id"`
	Name       Field[string] `json:"name"`
}

func (p SHDPatch) Validate() error {
	if !p.CategoryID.Present && !p.Name.Present {
		return invalid("patch must contain a writable field")
	}
	v := SHDInput{Name: "valid", CategoryID: 1}
	if p.CategoryID.Present {
		if p.CategoryID.Value == nil {
			return invalid("category_id cannot be null")
		}
		v.CategoryID = *p.CategoryID.Value
	}
	if p.Name.Present {
		if p.Name.Value == nil {
			return invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	return v.Validate()
}

type RoleInput struct {
	CategoryID int32  `json:"category_id"`
	Name       string `json:"name"`
}
type Role struct {
	ID int32 `json:"id"`
	RoleInput
}

func (v RoleInput) Validate() error {
	if strings.TrimSpace(v.Name) == "" || utf8.RuneCountInString(v.Name) > 100 {
		return invalid("name must contain 1–100 characters")
	}
	if v.CategoryID <= 0 {
		return invalid("category_id must be positive")
	}

	return nil
}

type RolePatch struct {
	CategoryID Field[int32]  `json:"category_id"`
	Name       Field[string] `json:"name"`
}

func (p RolePatch) Validate() error {
	if !p.CategoryID.Present && !p.Name.Present {
		return invalid("patch must contain a writable field")
	}
	v := RoleInput{Name: "valid", CategoryID: 1}
	if p.CategoryID.Present {
		if p.CategoryID.Value == nil {
			return invalid("category_id cannot be null")
		}
		v.CategoryID = *p.CategoryID.Value
	}
	if p.Name.Present {
		if p.Name.Value == nil {
			return invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	return v.Validate()
}

type CategoryNode struct {
	Category
	Children []*CategoryNode `json:"children"`
	Depth    int             `json:"depth"`
}
type Assignment struct {
	HOID       int32   `json:"ho_id"`
	CategoryID int32   `json:"category_id"`
	RoleID     int32   `json:"role_id"`
	RoleName   string  `json:"role_name"`
	SHDID      *int32  `json:"shd_id"`
	SHDName    *string `json:"shd_name"`
}
type ActorInput struct {
	SHDID Field[int32] `json:"shd_id"`
}

func (v ActorInput) Validate() error {
	if !v.SHDID.Present {
		return invalid("shd_id is required; use null to clear the actor")
	}
	if v.SHDID.Value != nil && *v.SHDID.Value <= 0 {
		return invalid("shd_id must be positive or null")
	}
	return nil
}

type Filter struct {
	CategoryID         *int32
	IncludeDescendants bool
	Search             string
	DateFrom, DateTo   *time.Time
	SHDID, RoleID      *int32
	Limit, Offset      int
}

func (f Filter) Validate() error {
	if f.Limit < 1 || f.Limit > 100 || f.Offset < 0 {
		return invalid("invalid pagination")
	}
	for _, id := range []*int32{f.CategoryID, f.SHDID, f.RoleID} {
		if id != nil && *id <= 0 {
			return invalid("filter IDs must be positive")
		}
	}
	if f.IncludeDescendants && f.CategoryID == nil {
		return invalid("include_descendants requires category_id")
	}
	if f.DateFrom != nil && f.DateTo != nil && !f.DateFrom.Before(*f.DateTo) {
		return invalid("date_from must be earlier than date_to")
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

func invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }
