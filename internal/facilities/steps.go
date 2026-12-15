package facilities

import (
	"context"

	"virelia/internal/platform/httpx"
)

func (r *Repository) Approve(
	ctx context.Context,
	id, adminID string,
) (*Facility, error) {
	return r.update(ctx, httpx.ErrNotPending, `
        UPDATE facilities SET
            status = 'approved',
            reviewed_by = $2,
            reviewed_at = now(),
            updated_at = now()
        WHERE id = $1
        AND status IN ('pending', 'checked')`,
		id, adminID)
}

func (r *Repository) Reject(
	ctx context.Context,
	id, adminID, reason string,
) (*Facility, error) {
	return r.update(ctx, httpx.ErrNotPending, `
        UPDATE facilities SET
            status = 'rejected',
            rejection_reason = $3,
            reviewed_by = $2,
            reviewed_at = now(),
            updated_at = now()
        WHERE id = $1
        AND status IN ('pending', 'checked')`,
		id, adminID, reason)
}
