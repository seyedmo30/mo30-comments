package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

func PruneIPs(ctx context.Context, retentionDays int) (users, comments int64, err error) {
	cutoff := date.Now(ctx).Add(-time.Duration(retentionDays) * 24 * time.Hour)
	users, err = db.Table("users").WhereNotNull("registration_ip").
		Where("created_at", "<", cutoff).Update(ctx, db.Values{"registration_ip": nil})
	if err != nil {
		return 0, 0, err
	}
	comments, err = db.Table("comments").WhereNotNull("ip_address").
		Where("created_at", "<", cutoff).Update(ctx, db.Values{"ip_address": nil})
	return users, comments, err
}
