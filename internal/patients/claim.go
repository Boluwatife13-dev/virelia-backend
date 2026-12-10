package patients

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

var ErrNoClaim = errors.New(
	"patient not found or already has an online account",
)

const claimHours = 48

func newClaimCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%08d", n.Int64()), nil
}

func (s *Service) ClaimCode(
	ctx context.Context,
	patientID string,
	staffID string,
) (string, error) {
	code, err := newClaimCode()
	if err != nil {
		return "", err
	}

	hash := s.ids.HashCode(code)

	err = s.repo.SaveClaimCode(ctx, patientID, hash, staffID)
	if err != nil {
		return "", err
	}

	return code, nil
}

func (r *Repository) SaveClaimCode(
	ctx context.Context,
	patientID string,
	hash string,
	staffID string,
) error {
	tag, err := r.db.Exec(ctx, `
		INSERT INTO claim_codes (
		  patient_id, code_hash, issued_by, expires_at
		)
		SELECT id, $2, $3, now() + make_interval(hours => $4)
		FROM patients
		WHERE id::text = $1 AND user_id IS NULL
		ON CONFLICT (patient_id) DO UPDATE SET
		  code_hash = EXCLUDED.code_hash,
		  issued_by = EXCLUDED.issued_by,
		  expires_at = EXCLUDED.expires_at,
		  attempts = 0,
		  created_at = now()`,
		patientID, hash, staffID, claimHours,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNoClaim
	}

	return nil
}