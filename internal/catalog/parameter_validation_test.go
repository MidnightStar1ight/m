package catalog

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestLab3Validation(t *testing.T) {
	id := int32(1)
	for _, v := range []ParamTypeInput{{Name: "", ParameterType: "int"}, {Name: "x", ParameterType: "integer"}, {Name: "x", ParameterType: "int", ParentID: enumPtr(int32(0))}} {
		if !errors.Is(v.Validate(), ErrInvalid) {
			t.Fatalf("accepted %+v", v)
		}
	}
	for _, v := range []ClassParameterInput{
		{Name: "x", CategoryID: &id},
		{Name: "x", ParameterID: &id, CategoryID: &id, MinValue: enumPtr(2.0), MaxValue: enumPtr(1.0)},
		{Name: "x", ParameterID: &id, CategoryID: &id, MaxValue: enumPtr(math.Inf(1))},
	} {
		if !errors.Is(v.Validate(), ErrInvalid) {
			t.Fatalf("accepted %+v", v)
		}
	}
	for _, v := range []ProductParameterValueInput{
		{ProductID: &id, FloatValue: enumPtr(1.0)},
		{ProductID: &id, ClassID: &id},
		{ProductID: &id, ClassID: &id, IntValue: enumPtr(int32(1)), FloatValue: enumPtr(1.0)},
	} {
		if !errors.Is(v.Validate(), ErrInvalid) {
			t.Fatalf("accepted %+v", v)
		}
	}
	var patch ClassParameterPatch
	if err := json.Unmarshal([]byte(`{"min_value":null,"is_required":false}`), &patch); err != nil {
		t.Fatal(err)
	}
	current := ClassParameterInput{Name: "x", ParameterID: &id, CategoryID: &id, MinValue: enumPtr(1.0), MaxValue: enumPtr(3.0), IsRequired: true}
	got, err := patch.Apply(current)
	if err != nil || got.MinValue != nil || got.MaxValue == nil || got.IsRequired || got.ParameterID != &id {
		t.Fatalf("patch=%+v %v", got, err)
	}
}
func TestProductSearchValidation(t *testing.T) {
	for _, body := range []string{
		`{"page":0}`, `{"limit":101}`, `{"include_descendants":true}`,
		`{"filters":[{"class_parameter_id":1,"op":"in","values":[]}]}`,
		`{"filters":[{"class_parameter_id":1,"op":"eq"}]}`,
		`{"filters":[{"class_parameter_id":0,"op":"eq","value":1}]}`,
		`{"filters":[{"class_parameter_id":1,"op":"between","min":1}]}`,
		`{"filters":[{"class_parameter_id":1,"op":"eq","value":1,"min":0}]}`,
	} {
		var v ProductSearchInput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatal(err)
		}
		if !errors.Is(v.Validate(), ErrInvalid) {
			t.Fatalf("accepted %s", body)
		}
	}
	for _, tc := range []struct{ kind, body string }{{"date", `"2026-01-01"`}, {"int", "2147483648"}, {"real", `"1"`}, {"string", "true"}, {"enum", "0"}, {"date", "null"}} {
		if _, err := searchScalar(json.RawMessage(tc.body), tc.kind); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted %+v", tc)
		}
	}
}
