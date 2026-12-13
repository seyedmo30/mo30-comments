package admincomments

import (
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pageurl"
)

type Filters struct {
	PageURL string `json:"page_url"`
	Status  string `json:"status"`
	UserID  int64  `json:"user_id"`
	Search  string `json:"search"`
	From    string `json:"from"`
	To      string `json:"to"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PageURL, rule.URLSchemes("http", "https")),
		rule.Field(&f.Status, rule.In("pending", "approved", "rejected")),
		rule.Field(&f.UserID, rule.Min(1)),
		rule.Field(&f.Search, rule.Max(200)),
		rule.Field(&f.From, rule.DateFormat("2006-01-02")),
		rule.Field(&f.To, rule.DateFormat("2006-01-02")),
	)
}

type StatusChange struct {
	Status string `json:"status"`
}

func (f *StatusChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("approved", "rejected")))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ModerateComment()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Comment]().With("user", "page")
	if filters.PageURL != "" {
		canonical, err := pageurl.Canonical(r, filters.PageURL)
		if err != nil {
			return web.Fail(&web.Error{Status: 400, Message: err.Error()})
		}
		page, err := model.Query[models.Page]().Where("url", "=", canonical).First(r)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return web.Fail(err)
		}
		query = query.Where("page_id", "=", page.ID)
	}
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}
	if filters.UserID > 0 {
		query = query.Where("user_id", "=", filters.UserID)
	}
	if filters.Search != "" {
		query = query.WhereLike("body", "%"+filters.Search+"%", false)
	}
	if filters.From != "" {
		from, _ := time.Parse("2006-01-02", filters.From)
		query = query.Where("created_at", ">=", from)
	}
	if filters.To != "" {
		to, _ := time.Parse("2006-01-02", filters.To)
		query = query.Where("created_at", "<", to.AddDate(0, 0, 1))
	}
	comments, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(comments.WithQueryString())
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ModerateComment()); err != nil {
		return web.Fail(err)
	}
	comment, err := model.FromRoute[models.Comment](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StatusChange]()
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	values := db.Values{"status": form.Status, "moderated_at": now, "moderated_by": models.CurrentUser(r).ID, "updated_at": now}
	if form.Status == "approved" {
		values["published_at"] = now
	} else {
		values["published_at"] = nil
	}
	if _, err := db.Table("comments").Where("id", "=", comment.ID).Update(r, values); err != nil {
		return web.Fail(err)
	}
	updated, err := model.Find[models.Comment](r, comment.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(updated)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ModerateComment()); err != nil {
		return web.Fail(err)
	}
	comment, err := model.FromRoute[models.Comment](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
