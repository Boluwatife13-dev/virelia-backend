package facilities

import (
    "context"
    "errors"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"

    "virelia/internal/platform/httpx"
    "virelia/internal/staff"
)

func (r *Repository) Approved(
    ctx context.Context,
    id string,
) (Facility, error) {
    var f Facility

    row := r.db.QueryRow(ctx, `
        SELECT `+columns+`
        FROM facilities
        WHERE id::text = $1
        AND status = 'approved'`, id)

    err := scan(row, &f)
    if errors.Is(err, pgx.ErrNoRows) {
        return f, httpx.ErrHospitalNotFound
    }

    return f, err
}

func (s *Service) ResendInvite(
    ctx context.Context,
    id string,
    adminID string,
) error {
    f, err := s.repo.Approved(ctx, id)
    if err != nil {
        return err
    }

    invite := staff.Invite{
        FacilityID: f.ID,
        Email:      f.AdminEmail,
        Role:       "hospital_admin",
        FirstName:  f.AdminFirstName,
        LastName:   f.AdminLastName,
        InvitedBy:  adminID,
    }

    return s.inviter.SendInvite(ctx, invite)
}

func resendRoutes(p *gin.RouterGroup, s *Service) {
    p.POST("/:id/resend-invite", func(c *gin.Context) {
        id := c.Param("id")
        me := c.GetString("user_id")

        err := s.ResendInvite(c, id, me)

        reply(c, 200, "invite sent again", err)
    })
}