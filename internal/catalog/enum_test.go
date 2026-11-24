package catalog

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

func enumPtr[T any](v T) *T { return &v }

func TestEnumInputValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input EnumInput
		valid bool
	}{
		{"valid", EnumInput{Name: "Flavor", EnumType: "string"}, true},
		{"blank", EnumInput{Name: " ", EnumType: "string"}, false},
		{"long", EnumInput{Name: strings.Repeat("я", 51), EnumType: "string"}, false},
		{"short", EnumInput{Name: "x", EnumType: "string", ShortName: enumPtr(strings.Repeat("x", 21))}, false},
		{"unknown type", EnumInput{Name: "x", EnumType: "other"}, false},
		{"parent", EnumInput{Name: "x", EnumType: "string", ParentID: enumPtr(int32(0))}, false},
		{"unit", EnumInput{Name: "x", EnumType: "string", UnitID: enumPtr(int32(-1))}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if (err == nil) != tc.valid {
				t.Fatal(err)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatal(err)
			}
		})
	}
}

func TestEnumValueTypes(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		input      EnumValueInput
		valid      bool
	}{
		{"string", "string", EnumValueInput{StringValue: enumPtr("")}, true},
		{"integer zero", "integer", EnumValueInput{IntValue: enumPtr(int32(0))}, true},
		{"float", "float", EnumValueInput{FloatValue: enumPtr(1.5)}, true},
		{"image", "image", EnumValueInput{ImageValue: enumPtr("https://example.com/image.png")}, true},
		{"wrong type", "integer", EnumValueInput{StringValue: enumPtr("1")}, false},
		{"multiple", "string", EnumValueInput{StringValue: enumPtr("x"), IntValue: enumPtr(int32(1))}, false},
		{"none", "string", EnumValueInput{}, false},
		{"unknown", "other", EnumValueInput{StringValue: enumPtr("x")}, false},
		{"long string", "string", EnumValueInput{StringValue: enumPtr(strings.Repeat("x", 21))}, false},
		{"blank image", "image", EnumValueInput{ImageValue: enumPtr(" ")}, false},
		{"nan", "float", EnumValueInput{FloatValue: enumPtr(math.NaN())}, false},
		{"infinity", "float", EnumValueInput{FloatValue: enumPtr(math.Inf(1))}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := tc.input
			v.Name = "value"
			v.EnumID = enumPtr(int32(1))
			if err := v.ValidateForType(tc.kind); (err == nil) != tc.valid {
				t.Fatal(err)
			}
		})
	}
	v := EnumValueInput{Name: "value", StringValue: enumPtr("x")}
	if !errors.Is(v.Validate(), ErrInvalid) {
		t.Fatal("missing enum accepted")
	}
	v.EnumID = enumPtr(int32(1))
	v.UnitID = enumPtr(int32(0))
	if v.Validate() == nil {
		t.Fatal("invalid unit accepted")
	}
}

func TestEnumPatchPresence(t *testing.T) {
	current := EnumInput{Name: "old", EnumType: "string", ShortName: enumPtr("short"), ParentID: enumPtr(int32(3))}
	var patch EnumPatch
	if err := json.Unmarshal([]byte(`{"name":"new","short_name":null}`), &patch); err != nil {
		t.Fatal(err)
	}
	v, err := patch.Apply(current)
	if err != nil {
		t.Fatal(err)
	}
	if v.Name != "new" || v.ShortName != nil || v.ParentID == nil || *v.ParentID != 3 || v.EnumType != "string" {
		t.Fatalf("%+v", v)
	}
	if err := patch.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{}`, `{"name":null}`, `{"enum_type":null}`} {
		var p EnumPatch
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			t.Fatal(err)
		}
		if p.Validate() == nil {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestEnumValuePatchPresence(t *testing.T) {
	current := EnumValueInput{Name: "old", EnumID: enumPtr(int32(1)), StringValue: enumPtr("x"), UnitID: enumPtr(int32(2))}
	var patch EnumValuePatch
	if err := json.Unmarshal([]byte(`{"string_value":null,"int_value":0,"ei_id":null}`), &patch); err != nil {
		t.Fatal(err)
	}
	if err := patch.Validate(); err != nil {
		t.Fatal(err)
	}
	v, err := patch.Apply(current)
	if err != nil {
		t.Fatal(err)
	}
	if v.StringValue != nil || v.IntValue == nil || *v.IntValue != 0 || v.UnitID != nil || v.EnumID == nil || *v.EnumID != 1 || v.Name != "old" {
		t.Fatalf("%+v", v)
	}
	for _, body := range []string{`{}`, `{"name":null}`, `{"enum_id":null}`} {
		var p EnumValuePatch
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			t.Fatal(err)
		}
		if p.Validate() == nil {
			t.Fatalf("accepted %s", body)
		}
	}
}
