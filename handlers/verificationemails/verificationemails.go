package verificationemails

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := rate.Attempt(r, "verification:user:"+strconv.FormatInt(user.ID, 10), rate.PerHour(3)); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": "If your email is unverified, a verification link has been sent."})
}
