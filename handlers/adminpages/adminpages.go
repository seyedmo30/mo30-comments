package adminpages

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Search string `json:"search"`
}

type statusCount struct {
	PageID int64  `db:"page_id"`
	Status string `db:"status"`
	Total  int    `db:"total"`
}

type pageSummary struct {
	models.Page
	PendingCommentsCount  int `json:"pending_comments_count"`
	ApprovedCommentsCount int `json:"approved_comments_count"`
	RejectedCommentsCount int `json:"rejected_comments_count"`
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
	query := model.Query[models.Page]().WithCount("comments")
	if filters.Search != "" {
		query = query.WhereLike("url", "%"+filters.Search+"%", false)
	}
	pages, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(pages.Items()))
	for _, page := range pages.Items() {
		ids = append(ids, page.ID)
	}
	counts, err := db.Table("comments").Select("page_id", "status").SelectRaw("count(*) as total").
		WhereIn("page_id", ids).GroupBy("page_id", "status").Get[statusCount](r)
	if err != nil {
		return web.Fail(err)
	}
	byPage := make(map[int64]map[string]int)
	for _, count := range counts {
		if byPage[count.PageID] == nil {
			byPage[count.PageID] = make(map[string]int)
		}
		byPage[count.PageID][count.Status] = count.Total
	}
	return web.JSON(pages.Map(func(page models.Page) pageSummary {
		return pageSummary{
			Page:                  page,
			PendingCommentsCount:  byPage[page.ID]["pending"],
			ApprovedCommentsCount: byPage[page.ID]["approved"],
			RejectedCommentsCount: byPage[page.ID]["rejected"],
		}
	}).WithQueryString())
}
