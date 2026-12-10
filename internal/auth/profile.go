package auth

import "context"


type Profile struct {
	User      *User    `json:"user"`
	Role      string   `json:"role"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Patient   *Patient `json:"patient,omitempty"`
}

func (s *Service) Me(
	ctx context.Context,
	userID string,
) (*Profile, error) {
	user, err := s.repo.FindUser(ctx, "id", userID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	role, err := s.repo.RoleOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	p := &Profile{User: user, Role: role.Name}

	
	if role.Name == RolePatient {
		patient, err := s.repo.FindPatient(ctx, userID)
		if err != nil {
			return nil, err
		}

		p.Patient = patient
		p.FirstName = patient.FirstName
		p.LastName = patient.LastName

		return p, nil
	}

	// Staff and admins keep theirs in the staff table.
	p.FirstName, p.LastName, err = s.repo.StaffName(ctx, userID)

	return p, err
}

func (r *Repository) StaffName(
	ctx context.Context,
	userID string,
) (string, string, error) {
	var first, last string

	err := r.db.QueryRow(ctx, `
		SELECT first_name, last_name
		FROM staff WHERE user_id = $1`, userID,
	).Scan(&first, &last)

	return first, last, dbError(err)
}