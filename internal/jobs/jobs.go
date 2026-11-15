package jobs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"virelia/internal/notify"
)

const every = 15 * time.Minute

func Start(
	ctx context.Context,
	db *pgxpool.Pool,
	mailer notify.Brevo,
) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		remind(ctx, db, mailer)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
