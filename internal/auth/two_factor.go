package auth

import (
	"context"
	"log"

	"virelia/internal/platform/httpx"
)

type TwoFactorRequest struct {
	ChallengeToken string `json:"challenge_token" binding:"required"`
	Code           string `json:"code" binding:"required,len=6,numeric"`
}

func (s *Service) VerifyTwoFactor(
	ctx context.Context,
	req TwoFactorRequest,
	agent string,
	ip string,
) (*TokenPair, error) {
	claims, err := parseToken(
		req.ChallengeToken,
		challengeIssuer,
		s.secret,
	)
	if err != nil {
		log.Printf("2fa: challenge token expired or invalid")
		return nil, err
	}

	if claims.Role == RolePlatformAdmin {
		return nil, httpx.ErrUseKey
	}

	secret, err := s.totpSecret(ctx, claims)
	if err != nil {
		return nil, httpx.ErrInvalidCode
	}

	if !checkTOTP(secret, req.Code) {
		log.Printf("2fa %s: code did not match (setup=%t)",
			claims.Subject, claims.TOTPSetup != "")
		return nil, httpx.ErrInvalidCode
	}

	if claims.TOTPSetup != "" {
		sealed, err := s.box.Seal(secret)
		if err != nil {
			return nil, err
		}

		err = s.repo.EnableTOTP(ctx, claims.Subject, sealed)
		if err != nil {
			return nil, err
		}
	}

	return s.issueTokens(ctx, claims.Subject, "", agent, ip)
}

func (s *Service) totpSecret(
	ctx context.Context,
	claims *Claims,
) (string, error) {
	role, err := s.repo.RoleOf(ctx, claims.Subject)
	if err != nil || role.Name == RolePatient {
		log.Printf("2fa %s: no active staff role: %v",
			claims.Subject, err)
		return "", httpx.ErrInvalidToken
	}

	if claims.TOTPSetup != "" {
		return claims.TOTPSetup, nil
	}

	if role.TOTPSecret == nil {
		log.Printf("2fa %s: no saved secret", claims.Subject)
		return "", httpx.ErrInvalidCode
	}

	secret, err := s.box.Open(*role.TOTPSecret)
	if err != nil {
		log.Printf("2fa %s: saved secret could not be decrypted, "+
			"ENCRYPTION_KEY differs from the one used at setup",
			claims.Subject)
	}

	return secret, err
}
