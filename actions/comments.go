package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

func PublishPendingComments(ctx context.Context, delay time.Duration) (int64, error) {
	now := date.Now(ctx)
	return db.Table("comments").
		Where("status", "=", "pending").
		Where("created_at", "<=", now.Add(-delay)).
		Update(ctx, db.Values{
			"status": "approved", "published_at": now, "updated_at": now,
		})
}
