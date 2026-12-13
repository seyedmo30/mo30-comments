package emailverifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	r = r.WithContext(auth.WithUser(r.Context(), &user))
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("VerificationResult", nil)
}
