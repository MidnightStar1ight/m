package catalog

import (
	"context"
)

func (r *ProductParameterValueRepository) List(ctx context.Context, f ProductParameterValueFilter) ([]ProductParameterValue, int, error) {
	return parameterPage(ctx, r.db, "product_parameter_value", productparametervaluesColumns, "($1::int IS NULL OR product_id=$1) AND ($2::int IS NULL OR class_id=$2)", "parameter_id", f.Limit, f.Offset, scanProductParameterValue, f.ProductID, f.ClassID)
}
func (r *ProductParameterValueRepository) ListForProduct(ctx context.Context, id int32, f ProductParameterValueFilter) ([]ProductParameterValue, int, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM product WHERE product_id=$1)", id).Scan(&exists); err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, ErrNotFound
	}
	f.ProductID = &id
	return r.List(ctx, f)
}
