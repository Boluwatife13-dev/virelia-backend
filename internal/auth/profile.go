package auth

import (
	"context"
	"errors"
)

var ErrNotPatient = errors.New("only patients can edit this profile")

type Profile struct {
	User      *User    `json:"user"`
	Role      string   `json:"role"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Patient   *Patient `json:"patient,omitempty"`
}

type ProfileRequest struct {
	Phone          string `json:"phone" binding:"omitempty,e164"`
	State          string `json:"state" binding:"omitempty,max=50"`
	Address        string `json:"address" binding:"omitempty,max=255"`
	EmergencyName  string `json:"emergency_contact_name" binding:"omitempty,max=100"`
	EmergencyPhone string `json:"emergency_contact_phone" binding:"omitempty,e164"`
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

	p.FirstName, p.LastName, err = s.repo.StaffName(ctx, userID)

	return p, err
}

func (s *Service) UpdateProfile(
	ctx context.Context,
	userID string,
	req ProfileRequest,
) (*Profile, error) {
	role, err := s.repo.RoleOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	if role.Name != RolePatient {
		return nil, ErrNotPatient
	}

	err = s.repo.UpdatePatientProfile(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return s.Me(ctx, userID)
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

func (r *Repository) UpdatePatientProfile(
	ctx context.Context,
	userID string,
	req ProfileRequest,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if req.Phone != "" {
		_, err = tx.Exec(ctx, `
			UPDATE users
			SET phone = $2, updated_at = now()
			WHERE id = $1`, userID, req.Phone)

		if err != nil {
			return dbError(err)
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE patients SET
		  state = COALESCE(NULLIF($2, ''), state),
		  address = COALESCE(NULLIF($3, ''), address),
		  emergency_contact_name =
		    COALESCE(NULLIF($4, ''), emergency_contact_name),
		  emergency_contact_phone =
		    COALESCE(NULLIF($5, ''), emergency_contact_phone),
		  updated_at = now()
		WHERE user_id = $1`,
		userID, req.State, req.Address,
		req.EmergencyName, req.EmergencyPhone,
	)
	if err != nil {
		return dbError(err)
	}

	return tx.Commit(ctx)
}