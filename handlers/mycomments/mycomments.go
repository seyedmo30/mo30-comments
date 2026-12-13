package mycomments

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Comment struct {
	ID          int64      `json:"id"`
	PageURL     string     `json:"page_url"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
}

func Index(r *web.Request) *web.Response {
	comments, err := model.Query[models.Comment]().With("page").
		Where("user_id", "=", models.CurrentUser(r).ID).
		OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(comments.Map(func(comment models.Comment) Comment {
		return Comment{ID: comment.ID, PageURL: comment.Page.URL, Body: comment.Body, Status: comment.Status,
			CreatedAt: comment.CreatedAt, PublishedAt: comment.PublishedAt}
	}).WithQueryString())
}
