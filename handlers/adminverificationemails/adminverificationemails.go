package adminverificationemails

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ModerateComment()); err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](r, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "verification:user:"+strconv.FormatInt(user.ID, 10), rate.PerHour(3)); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": "If the email is unverified, a verification link has been sent."})
}
