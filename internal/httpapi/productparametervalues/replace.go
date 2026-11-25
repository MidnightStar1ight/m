package productparametervalues

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Replace(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input catalog.ReplaceParameterValuesInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if input.Values == nil || len(input.Values) > 100 {
		httpx.Error(w, 400, "validation_error", "values must be an array with at most 100 entries")
		return
	}
	for _, v := range input.Values {
		input := catalog.ProductParameterValueInput{ProductID: &id, ClassID: v.ClassID, EnumValueID: v.EnumValueID, IntValue: v.IntValue, FloatValue: v.FloatValue, StringValue: v.StringValue, DateValue: v.DateValue}
		if err := input.Validate(); err != nil {
			httpx.RepositoryError(w, err, "product_parameter_value")
			return
		}
	}
	result, err := h.store.ReplaceForProduct(r.Context(), id, input)
	if err != nil {
		httpx.RepositoryError(w, err, "product_parameter_value")
		return
	}
	httpx.JSON(w, 200, result)
}
