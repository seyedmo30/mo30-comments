package comments

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pageurl"
)

type Query struct {
	PageURL string `json:"page_url"`
}

func (q *Query) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.PageURL, rule.Required, rule.URLSchemes("http", "https")))
}

type Submission struct {
	PageURL string `json:"page_url"`
	Body    string `json:"body"`
}

func (f *Submission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PageURL, rule.Required, rule.URLSchemes("http", "https"), rule.Func(func(ctx context.Context, field validation.Field) error {
			if _, err := pageurl.Canonical(ctx, field.String()); err != nil {
				return field.Fail(err.Error())
			}
			return nil
		})),
		rule.Field(&f.Body, rule.Required, rule.Max(2000)),
	)
}

type PublicComment struct {
	ID          int64      `json:"id"`
	AuthorName  string     `json:"author_name"`
	Body        string     `json:"body"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	canonical, err := pageurl.Canonical(r, query.PageURL)
	if err != nil {
		return web.Fail(&web.Error{Status: 400, Message: err.Error()})
	}
	page, err := model.Query[models.Page]().Where("url", "=", canonical).First(r)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}
	comments, err := model.Query[models.Comment]().With("user").
		Where("page_id", "=", page.ID).Where("status", "=", "approved").
		OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(comments.Map(func(comment models.Comment) PublicComment {
		return PublicComment{ID: comment.ID, AuthorName: comment.User.Name, Body: comment.Body,
			CreatedAt: comment.CreatedAt, PublishedAt: comment.PublishedAt}
	}).WithQueryString())
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Submission]()
	if err != nil {
		return web.Fail(err)
	}
	canonical, err := pageurl.Canonical(r, form.PageURL)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if _, err := rate.Attempt(r, "comments:user:"+strconv.FormatInt(user.ID, 10), rate.PerHour(10)); err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "comments:ip:"+r.IP(), rate.PerHour(15)); err != nil {
		return web.Fail(err)
	}
	page, _, err := model.FirstOrCreate[models.Page](r, db.Values{"url": canonical}, nil)
	if err != nil {
		return web.Fail(err)
	}
	ip := r.IP()
	comment := models.Comment{UserID: user.ID, PageID: page.ID, Body: form.Body, Status: "pending", IPAddress: &ip}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"id": comment.ID, "status": comment.Status, "page_url": canonical, "body": comment.Body})
}
