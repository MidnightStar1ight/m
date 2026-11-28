package operations

import "context"

const assignmentSelect = "SELECT a.ho_id,a.category_id,a.role_id,r.name AS role_name,a.shd_id,s.name AS shd_name FROM ho_role_assignment a JOIN ho_class_role r ON r.role_id=a.role_id LEFT JOIN shd s ON s.shd_id=a.shd_id"

func (r *HORepository) Assignments(ctx context.Context, id int32) ([]Assignment, error) {
	if err := requireRecord(ctx, r.db, "ho", "ho_id", id); err != nil {
		return nil, err
	}
	return readList[Assignment](ctx, r.db, assignmentSelect+" WHERE a.ho_id=$1 ORDER BY a.role_id", id)
}
func (r *HORepository) Assignment(ctx context.Context, id, role int32) (Assignment, error) {
	return readOne[Assignment](r.db.QueryRow(ctx, "SELECT to_jsonb(t) FROM ("+assignmentSelect+" WHERE a.ho_id=$1 AND a.role_id=$2) t", id, role))
}
func (r *HORepository) SetActor(ctx context.Context, id, role int32, v ActorInput) (Assignment, error) {
	if err := v.Validate(); err != nil {
		return Assignment{}, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SELECT set_ho_actor($1,$2,$3)", id, role, v.SHDID.Value); err != nil {
		return Assignment{}, storageError(err, false)
	}
	result, err := readOne[Assignment](tx.QueryRow(ctx, "SELECT to_jsonb(t) FROM ("+assignmentSelect+" WHERE a.ho_id=$1 AND a.role_id=$2) t", id, role))
	if err != nil {
		return Assignment{}, err
	}
	return result, storageError(tx.Commit(ctx), false)
}
