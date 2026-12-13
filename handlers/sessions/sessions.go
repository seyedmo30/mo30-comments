package sessions

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/tokens"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	key := "login:" + form.Email + "|" + r.IP()
	limit := rate.PerMinute(5)
	if _, err := rate.Check(r, key, limit); err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().Where("email", "=", form.Email).First(r)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}
	if err != nil || !hash.Check(form.Password, user.Password) {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		return web.Fail(&web.Error{Status: http.StatusUnauthorized, Message: "Invalid credentials."})
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}
	token, err := tokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"user": user, "token": token, "token_type": "Bearer"})
}
