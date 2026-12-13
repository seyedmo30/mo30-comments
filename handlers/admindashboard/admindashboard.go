package admindashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ModerateComment()); err != nil {
		return web.Fail(err)
	}
	total, err := db.Table("comments").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := db.Table("comments").Where("status", "=", "pending").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	approved, err := db.Table("comments").Where("status", "=", "approved").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rejected, err := db.Table("comments").Where("status", "=", "rejected").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	users, err := db.Table("users").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	pages, err := db.Table("pages").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"total_comments": total, "pending_comments": pending,
		"approved_comments": approved, "rejected_comments": rejected, "total_users": users, "total_pages": pages})
}
