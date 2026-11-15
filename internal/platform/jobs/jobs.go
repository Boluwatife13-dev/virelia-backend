package jobs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"virelia/internal/notify"
)

// every is how often the background checks run.
const every = 15 * time.Minute

// Start runs the reminder check now, then every
// 15 minutes, until the app shuts down.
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
