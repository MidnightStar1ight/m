package technology

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"sort"
)

type RouteRepository struct{ db *pgxpool.Pool }

func NewRouteRepository(db *pgxpool.Pool) *RouteRepository { return &RouteRepository{db} }

const operationQuery = `SELECT t.*,COALESCE((SELECT jsonb_agg(jsonb_build_object(
 'input_product_id',i.product_id,'input_num',i.num,'quantity',e.quantity,'for_quantity',e.for_quantity)
 ORDER BY i.product_id,i.num) FROM operation_input e JOIN tm i ON i.tm_id=e.input_tm_id
 WHERE e.output_tm_id=t.tm_id),'[]'::jsonb) AS inputs FROM tm t `

func readRoute(ctx context.Context, tx pgx.Tx, id int32) ([]Operation, error) {
	rows, err := tx.Query(ctx, "SELECT to_jsonb(o) FROM ("+operationQuery+"WHERE t.product_id=$1 ORDER BY t.num) o", id)
	if err != nil {
		return nil, storageError(err, false)
	}
	defer rows.Close()
	out := []Operation{}
	for rows.Next() {
		v, e := readOne[Operation](rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, storageError(rows.Err(), false)
}
func requireProduct(ctx context.Context, tx pgx.Tx, id int32) error {
	var found int32
	return storageError(tx.QueryRow(ctx, "SELECT product_id FROM product WHERE product_id=$1", id).Scan(&found), false)
}
func (r *RouteRepository) Route(ctx context.Context, id int32) ([]Operation, error) {
	tx, e := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	if e = requireProduct(ctx, tx, id); e != nil {
		return nil, e
	}
	out, e := readRoute(ctx, tx, id)
	if e != nil {
		return nil, e
	}
	return out, storageError(tx.Commit(ctx), false)
}
func (r *RouteRepository) Operation(ctx context.Context, id int32) (Operation, error) {
	return readOne[Operation](r.db.QueryRow(ctx, "SELECT to_jsonb(o) FROM ("+operationQuery+"WHERE t.tm_id=$1) o", id))
}

// Replace is atomic. Internal inputs resolve after all positions have been inserted.
// Lock ordering matches lab6 SQL triggers: product table, product row, then tm/inputs.
// Incomplete drafts are allowed; recursive calculations and freeze validate completeness.
func (r *RouteRepository) Replace(ctx context.Context, id int32, v RouteInput) ([]Operation, error) {
	if e := v.Validate(); e != nil {
		return nil, e
	}
	tx, e := r.db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "LOCK TABLE product IN SHARE ROW EXCLUSIVE MODE"); e != nil {
		return nil, storageError(e, false)
	}
	var frozen bool
	if e = tx.QueryRow(ctx, "SELECT frozen_at IS NOT NULL FROM product WHERE product_id=$1 FOR UPDATE", id).Scan(&frozen); e != nil {
		return nil, storageError(e, false)
	}
	if frozen {
		return nil, ErrConflict
	}
	if _, e = tx.Exec(ctx, "DELETE FROM operation_input WHERE output_tm_id IN (SELECT tm_id FROM tm WHERE product_id=$1)", id); e != nil {
		return nil, storageError(e, false)
	}
	if _, e = tx.Exec(ctx, "DELETE FROM tm WHERE product_id=$1", id); e != nil {
		return nil, storageError(e, false)
	}
	positions := append([]Position(nil), v.Operations...)
	sort.Slice(positions, func(i, j int) bool { return positions[i].Num < positions[j].Num })
	ids := map[int32]int32{}
	for _, p := range positions {
		var tmID int32
		e = tx.QueryRow(ctx, `INSERT INTO tm(product_id,num,operation_category_id,profession_category_id,grc_id,qualification_id,is_purchase,setup_time,run_time)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8::numeric,$9::numeric) RETURNING tm_id`, id, p.Num, p.CategoryID, p.ProfessionID, p.GRCID, p.QualificationID, p.IsPurchase, p.SetupTime.String(), p.RunTime.String()).Scan(&tmID)
		if e != nil {
			return nil, storageError(e, false)
		}
		ids[p.Num] = tmID
	}
	for _, p := range positions {
		for _, i := range p.Inputs {
			var source int32
			e = tx.QueryRow(ctx, "SELECT tm_id FROM tm WHERE product_id=$1 AND num=$2", i.ProductID, i.Num).Scan(&source)
			if errors.Is(e, pgx.ErrNoRows) {
				return nil, invalid("referenced input position does not exist")
			}
			if e != nil {
				return nil, storageError(e, false)
			}
			if _, e = tx.Exec(ctx, "INSERT INTO operation_input(output_tm_id,input_tm_id,quantity,for_quantity) VALUES($1,$2,$3::numeric,$4::numeric)", ids[p.Num], source, i.Quantity.String(), i.ForQuantity.String()); e != nil {
				return nil, storageError(e, false)
			}
		}
	}
	out, e := readRoute(ctx, tx, id)
	if e != nil {
		return nil, e
	}
	return out, storageError(tx.Commit(ctx), false)
}
func (r *RouteRepository) Expanded(ctx context.Context, id int32) ([]Expanded, error) {
	return readList[Expanded](ctx, r.db, "SELECT * FROM find_tm($1)", id)
}

func txList[T any](ctx context.Context, tx pgx.Tx, query string, args ...any) ([]T, error) {
	rows, e := tx.Query(ctx, "SELECT to_jsonb(v) FROM ("+query+") v", args...)
	if e != nil {
		return nil, storageError(e, false)
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, e := readOne[T](rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, storageError(rows.Err(), false)
}

// Materials sums purchased leaves along every path, without adding the lab5 BOM.
// byOperation interprets id as tm_id and quantity as that operation's output amount.
func (r *RouteRepository) Materials(ctx context.Context, id int32, q json.Number, byOperation bool) (Materials, error) {
	out := Materials{Quantity: q, Data: []Material{}}
	if e := ValidateQuantity(q); e != nil {
		return out, e
	}
	tx, e := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	meta := "SELECT product_id,ei_id FROM product WHERE product_id=$1"
	fn := "sum_mr"
	if byOperation {
		meta = "SELECT p.product_id,p.ei_id FROM tm t JOIN product p USING(product_id) WHERE t.tm_id=$1"
		fn = "mr_q"
		out.TMID = &id
	}
	var unit *int32
	if e = tx.QueryRow(ctx, meta, id).Scan(&out.ProductID, &unit); e != nil {
		return out, storageError(e, false)
	}
	if unit == nil {
		return out, ErrConflict
	}
	out.UnitID = *unit
	out.Data, e = txList[Material](ctx, tx, "SELECT * FROM "+fn+"($1,$2::numeric)", id, q.String())
	if e != nil {
		return out, e
	}
	return out, storageError(tx.Commit(ctx), false)
}

// Labor aggregates demand by operation before charging setup_time once per batch.
// One request is one batch; results are person-minutes grouped by profession/qualification.
func (r *RouteRepository) Labor(ctx context.Context, id int32, q json.Number) (LaborResult, error) {
	out := LaborResult{ProductID: id, Quantity: q, TimeUnit: "person_minute", Data: []Labor{}}
	if e := ValidateQuantity(q); e != nil {
		return out, e
	}
	var e error
	out.Data, e = readList[Labor](ctx, r.db, "SELECT * FROM tr_to($1,$2::numeric)", id, q.String())
	return out, e
}
