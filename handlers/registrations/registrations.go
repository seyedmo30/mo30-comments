package registrations

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/tokens"
)

type Registration struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	if err := tokens.Configured(r); err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	ip := r.IP()
	user := models.User{Name: form.Name, Email: form.Email, Password: hashed, Role: "user", RegistrationIP: &ip}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	token, err := tokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"user": user, "token": token, "token_type": "Bearer"})
}
