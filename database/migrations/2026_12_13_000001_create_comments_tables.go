package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentsTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("user")
		table.String("registration_ip").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("url").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("page_id").Constrained().CascadeOnDelete()
		table.Text("body")
		table.String("status").Default("pending")
		table.String("ip_address").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamp("moderated_at").Nullable()
		table.ForeignID("moderated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("page_id", "status")
		table.Index("status", "created_at")
		table.Index("user_id")
	})
}
