package auth

import (
	"context"
	"crypto/hmac"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrBadClaim = errors.New("invalid or expired claim code")
	ErrTooYoung = errors.New("patients under 18 can't claim an account yet")
)

type ClaimRequest struct {
	NetworkID   string `json:"network_id" binding:"required,max=20"`
	Code        string `json:"code" binding:"required,len=8,numeric"`
	Email       string `json:"email" binding:"required,email"`
	Phone       string `json:"phone" binding:"required,e164"`
	Password    string `json:"password" binding:"required,min=8,max=72"`
	AcceptTerms bool   `json:"accept_terms" binding:"required"`
}

func (s *Service) Claim(ctx context.Context, req ClaimRequest) error {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password), bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	user := &User{
		Email:        normalize(req.Email),
		Phone:        req.Phone,
		PasswordHash: string(hash),
	}

	network := strings.ToUpper(strings.TrimSpace(req.NetworkID))
	codeHash := hashCode(req.Code, s.secret)

	err = s.repo.ClaimPatient(ctx, network, codeHash, user)
	if err != nil {
		return err
	}

	return s.sendCode(ctx, user, PurposeVerifyEmail)
}

func (r *Repository) ClaimPatient(
	ctx context.Context,
	networkID string,
	codeHash string,
	u *User,
) error {
	var patientID, savedHash string
	var dob time.Time

	err := r.db.QueryRow(ctx, `
		UPDATE claim_codes c
		SET attempts = c.attempts + 1
		FROM patients p
		WHERE c.patient_id = p.id
		  AND p.network_id = $1
		  AND p.user_id IS NULL
		  AND c.attempts < $2
		  AND c.expires_at > now()
		RETURNING p.id, c.code_hash, p.date_of_birth`,
		networkID, maxAttempts,
	).Scan(&patientID, &savedHash, &dob)

	if errors.Is(dbError(err), ErrNotFound) {
		return ErrBadClaim
	}
	if err != nil {
		return err
	}

	if !hmac.Equal([]byte(savedHash), []byte(codeHash)) {
		return ErrBadClaim
	}

	if dob.AddDate(18, 0, 0).After(time.Now()) {
		return ErrTooYoung
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, phone, password_hash)
		VALUES ($1, $2, $3) RETURNING id`,
		u.Email, u.Phone, u.PasswordHash,
	).Scan(&u.ID)
	if err != nil {
		return dbError(err)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE patients
		SET user_id = $1,
		    terms_accepted_at = now(),
		    updated_at = now()
		WHERE id = $2 AND user_id IS NULL`,
		u.ID, patientID,
	)
	if err != nil {
		return dbError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrBadClaim
	}

	_, err = tx.Exec(ctx,
		"DELETE FROM claim_codes WHERE patient_id = $1", patientID,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}