package adminusers

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Search string `json:"search"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Search, rule.Max(200)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ModerateComment()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.User]().WithCount("comments")
	if filters.Search != "" {
		query = query.WhereLike("email", "%"+filters.Search+"%", false)
	}
	users, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(users.WithQueryString())
}
