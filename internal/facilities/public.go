package facilities

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrNoHospital = errors.New("hospital not found")

type Public struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	State   string `json:"state"`
	Address string `json:"address"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Doctors int    `json:"doctors"`
}

const publicHospital = `
	SELECT f.id, f.name, f.facility_type, f.state,
		f.address, f.email, f.phone,
		(
			SELECT count(*)::int
			FROM staff s
			JOIN doctor_profiles p ON p.user_id = s.user_id
			WHERE s.facility_id = f.id
			AND s.role = 'doctor'
			AND s.status = 'active'
			AND p.accepting
		)
	FROM facilities f
	WHERE f.id::text = $1
	AND f.status = 'approved'`

func (s *Service) Public(
	ctx context.Context,
	id string,
) (*Public, error) {
	var h Public

	err := s.repo.db.QueryRow(ctx, publicHospital, id).Scan(
		&h.ID, &h.Name, &h.Type, &h.State,
		&h.Address, &h.Email, &h.Phone, &h.Doctors,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoHospital
	}

	return &h, err
}
