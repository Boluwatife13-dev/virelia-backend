package manage

import (
    "context"
    "errors"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"

    "virelia/internal/platform/httpx"
)

var ErrNoFacility = errors.New("hospital not found or not in that state")

var suspendCodes = map[error]int{
    ErrNoFacility: 404,
}

type ReasonRequest struct {
    Reason string `json:"reason" binding:"required,max=500"`
}

func (s *Service) Suspend(
    ctx context.Context,
    facilityID, adminID, reason string,
) error {
    return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
        tag, err := tx.Exec(ctx, `
            UPDATE facilities
            SET status = 'suspended',
                suspension_reason = $2,
                reviewed_by = $3,
                reviewed_at = now(),
                updated_at = now()
            WHERE id::text = $1
            AND status = 'approved'`,
            facilityID, strings.TrimSpace(reason), adminID)
        if err != nil {
            return err
        }

        if tag.RowsAffected() == 0 {
            return ErrNoFacility
        }

        _, err = tx.Exec(ctx, `
            UPDATE refresh_tokens
            SET revoked_at = now()
            WHERE revoked_at IS NULL
            AND user_id IN (
              SELECT user_id FROM staff
              WHERE facility_id::text = $1
            )`, facilityID)

        return err
    })
}

func (s *Service) Reinstate(
    ctx context.Context,
    facilityID, adminID string,
) error {
    return s.change(ctx, ErrNoFacility, `
        UPDATE facilities
        SET status = 'approved',
            suspension_reason = NULL,
            reviewed_by = $2,
            reviewed_at = now(),
            updated_at = now()
        WHERE id::text = $1
        AND status = 'suspended'`,
        facilityID, adminID)
}

func suspendRoutes(r *gin.RouterGroup, s *Service, g Guards) {
    p := r.Group("/platform/facilities/:id", g.Login, g.Platform)

    p.POST("/suspend", func(c *gin.Context) {
        var req ReasonRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.Suspend(c, c.Param("id"), me(c), req.Reason)

        reply(c, suspendCodes, 200,
            gin.H{"message": "hospital suspended, staff logged out"}, err)
    })

    p.POST("/reinstate", func(c *gin.Context) {
        err := s.Reinstate(c, c.Param("id"), me(c))

        reply(c, suspendCodes, 200,
            gin.H{"message": "hospital reinstated"}, err)
    })
}