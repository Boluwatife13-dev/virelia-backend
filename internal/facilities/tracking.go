package facilities

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrNoApplication = errors.New("application not found")

type Tracking struct {
	Name            string    `json:"name"`
	Status          string    `json:"status"`
	RejectionReason *string   `json:"rejection_reason"`
	Documents       []string  `json:"documents"`
	CreatedAt       time.Time `json:"created_at"`
}

func (s *Service) Track(
	ctx context.Context,
	code string,
) (*Tracking, error) {
	_, t, err := s.repo.FindByTracking(ctx, code)

	return t, err
}

func (r *Repository) FindByTracking(
	ctx context.Context,
	code string,
) (string, *Tracking, error) {
	var id string
	var t Tracking

	err := r.db.QueryRow(ctx, `
		SELECT id, name, status, rejection_reason, created_at
		FROM facilities WHERE tracking_code = $1`, code,
	).Scan(&id, &t.Name, &t.Status, &t.RejectionReason, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrNoApplication
	}
	if err != nil {
		return "", nil, err
	}

	rows, _ := r.db.Query(ctx, `
		SELECT kind FROM facility_documents
		WHERE facility_id = $1 ORDER BY kind`, id)

	t.Documents, err = pgx.CollectRows(rows, pgx.RowTo[string])

	return id, &t, err
}