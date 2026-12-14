package manage

import (
    "context"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"

    "virelia/internal/platform/httpx"
)

type Service struct {
    db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
    return &Service{db}
}

type Guards struct {
    Login    gin.HandlerFunc
    Platform gin.HandlerFunc
    Hospital gin.HandlerFunc
    Doctor   gin.HandlerFunc
    Desk     gin.HandlerFunc
    Patient  gin.HandlerFunc
}

func (s *Service) change(
    ctx context.Context,
    missing error,
    query string,
    args ...any,
) error {
    tag, err := s.db.Exec(ctx, query, args...)

    if err == nil && tag.RowsAffected() == 0 {
        return missing
    }

    return err
}

func reply(
    c *gin.Context,
    known map[error]int,
    status int,
    data any,
    err error,
) {
    httpx.Respond(c, status, data, err, known)
}

func me(c *gin.Context) string {
    return c.GetString("user_id")
}