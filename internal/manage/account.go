package manage

import (
    "context"
    "errors"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"
    "golang.org/x/crypto/bcrypt"

    "virelia/internal/platform/httpx"
)

var ErrBadPassword = errors.New("wrong password")

var accountCodes = map[error]int{
    ErrBadPassword: 403,
}

type DeleteRequest struct {
    Password string `json:"password" binding:"required"`
}

func (s *Service) DeleteAccount(
    ctx context.Context,
    userID, password string,
) error {
    var hash string

    err := s.db.QueryRow(ctx,
        `SELECT password_hash FROM users WHERE id = $1`, userID,
    ).Scan(&hash)
    if err != nil {
        return err
    }

    err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    if err != nil {
        return ErrBadPassword
    }

    return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
        _, err := tx.Exec(ctx, `
            UPDATE users
            SET status = 'deactivated',
                email = 'deleted-' || id || '@virelia.invalid',
                phone = 'deleted-' || id,
                password_hash = '!',
                deleted_at = now(),
                updated_at = now()
            WHERE id = $1`, userID)
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            UPDATE patients
            SET address = NULL,
                emergency_contact_name = NULL,
                emergency_contact_phone = NULL,
                updated_at = now()
            WHERE user_id = $1`, userID)
        if err != nil {
            return err
        }

        _, err = tx.Exec(ctx, `
            UPDATE refresh_tokens
            SET revoked_at = now()
            WHERE user_id = $1
            AND revoked_at IS NULL`, userID)

        return err
    })
}

func accountRoutes(r *gin.RouterGroup, s *Service, g Guards) {
    m := r.Group("/me", g.Login, g.Patient)

    m.POST("/delete-account", func(c *gin.Context) {
        var req DeleteRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.DeleteAccount(c, me(c), req.Password)

        reply(c, accountCodes, 200, gin.H{
            "message": "account deleted; medical records are kept as the law requires",
        }, err)
    })
}