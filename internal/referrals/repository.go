package referrals

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db}
}

const referralColumns = `
	SELECT
		r.id, r.status,
		p.first_name || ' ' || p.last_name, p.network_id,
		d.first_name || ' ' || d.last_name,
		ff.name, tf.name,
		r.specialty, r.urgency, r.reason, r.question,
		r.share_records, r.respond_by, r.decline_reason,
		r.appointment_id::text, r.created_at
	FROM referrals r
	JOIN patients p ON p.id = r.patient_id
	JOIN staff d ON d.user_id = r.from_doctor_id
	JOIN facilities ff ON ff.id = r.from_facility_id
	JOIN facilities tf ON tf.id = r.to_facility_id`

func (r *Repository) list(
	ctx context.Context,
	where string,
	args ...any,
) ([]Referral, error) {
	sql := referralColumns + " WHERE " + where +
		" ORDER BY r.created_at DESC LIMIT 100"

	rows, _ := r.db.Query(ctx, sql, args...)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Referral])
}
