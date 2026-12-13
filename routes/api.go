package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/admincomments"
	"app/handlers/admindashboard"
	"app/handlers/adminpages"
	"app/handlers/adminusers"
	"app/handlers/adminverificationemails"
	"app/handlers/comments"
	"app/handlers/mycomments"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/verificationemails"
	"app/support/tokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	api := route.Prefix("/v1")
	api.Post("/auth/register", registrations.Store).Middleware(middleware.ThrottlePerDay(3).WithBucket("registration"))
	api.Post("/auth/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
	api.Get("/comments", comments.Index).Middleware(middleware.ThrottlePerMinute(60).WithBucket("public-comments"))
	authenticated := api.Middleware(auth.Via(tokens.User))
	authenticated.Get("/auth/me", accounts.Show)
	authenticated.Post("/auth/verification", verificationemails.Store).Middleware(middleware.ThrottlePerHour(3).WithBucket("verification-email"))
	authenticated.Get("/me/comments", mycomments.Index)
	authenticated.Post("/comments", comments.Store).Middleware(middleware.ThrottlePerMinute(3).WithBucket("comment-submissions"))
	admin := authenticated.Prefix("/admin")
	admin.Get("/dashboard", admindashboard.Show)
	admin.Get("/comments", admincomments.Index)
	admin.Get("/pages", adminpages.Index)
	admin.Get("/users", adminusers.Index)
	admin.Post("/users/{id}/verification", adminverificationemails.Store).Middleware(middleware.ThrottlePerHour(12).WithBucket("admin-verification-email"))
	admin.Patch("/comments/{id}/status", admincomments.Update)
	admin.Delete("/comments/{id}", admincomments.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
