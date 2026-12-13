package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/support/tokens"
	"app/tests"
)

func TestCommentsStayPrivateUntilApprovedAndCanBeRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))
	admin := client.Create(factories.User, func(user *models.User) { user.Role = "admin" })
	userToken, err := tokens.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	adminToken, err := tokens.Issue(client.Context(), &admin)
	if err != nil {
		t.Fatal(err)
	}
	pageURL := "https://example.github.io/post?utm_source=test"
	canonical := "https://example.github.io/post"
	publicURL := "/api/v1/comments?page_url=" + url.QueryEscape(canonical)
	client.PostJSON("/api/v1/comments", map[string]any{"page_url": pageURL, "body": "Hello"}).AssertUnauthorized()
	created := client.WithToken(userToken).PostJSON("/api/v1/comments", map[string]any{
		"page_url": pageURL, "body": "Hello",
	}).AssertCreated().AssertJSONPath("status", "pending").JSON[struct {
		ID int64 `json:"id"`
	}]()
	client.AssertDatabaseHas("pages", db.Values{"url": canonical})
	client.GetJSON(publicURL).AssertOK().AssertJSONCount("data", 0)
	client.WithToken(userToken).GetJSON("/api/v1/me/comments").AssertOK().AssertJSONPath("data.0.status", "pending")
	path := "/api/v1/admin/comments/" + strconv.FormatInt(created.ID, 10) + "/status"
	client.WithToken(userToken).PatchJSON(path, map[string]any{"status": "approved"}).AssertForbidden()
	client.WithToken(adminToken).PatchJSON(path, map[string]any{"status": "approved"}).
		AssertOK().AssertJSONPath("status", "approved")
	client.WithToken(adminToken).GetJSON("/api/v1/admin/dashboard").AssertOK().
		AssertJSONPath("approved_comments", 1)
	client.WithToken(adminToken).GetJSON("/api/v1/admin/comments?status=approved").AssertOK().
		AssertJSONPath("data.0.id", created.ID)
	client.WithToken(adminToken).GetJSON("/api/v1/admin/pages").AssertOK().
		AssertJSONPath("data.0.comments_count", 1).
		AssertJSONPath("data.0.approved_comments_count", 1).
		AssertJSONPath("data.0.pending_comments_count", 0).
		AssertJSONPath("data.0.rejected_comments_count", 0)
	client.GetJSON(publicURL).AssertOK().AssertJSONPath("data.0.body", "Hello").
		AssertJSONMissingPath("data.0.email").AssertJSONMissingPath("data.0.ip_address")
	client.WithToken(adminToken).PatchJSON(path, map[string]any{"status": "rejected"}).AssertOK()
	client.GetJSON(publicURL).AssertOK().AssertJSONCount("data", 0)
	client.WithToken(adminToken).DeleteJSON("/api/v1/admin/comments/" + strconv.FormatInt(created.ID, 10)).AssertNoContent()
	client.AssertDatabaseMissing("comments", db.Values{"id": created.ID})
}

func TestCommentSubmissionValidatesPageAndBody(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token, err := tokens.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).PostJSON("/api/v1/comments", map[string]any{
		"page_url": "https://other.example/post", "body": "Hello",
	}).AssertUnprocessable()
	client.WithToken(token).PostJSON("/api/v1/comments", map[string]any{
		"page_url": "https://example.github.io/post", "body": " ",
	}).AssertUnprocessable()
	client.AssertDatabaseCount("comments", 0)
}

func TestAdminListsRequireAdminAccess(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	admin := client.Create(factories.User, func(user *models.User) { user.Role = "admin" })
	userToken, err := tokens.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	adminToken, err := tokens.Issue(client.Context(), &admin)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"dashboard", "comments", "pages", "users"} {
		client.GetJSON("/api/v1/admin/" + path).AssertUnauthorized()
		client.WithToken(userToken).GetJSON("/api/v1/admin/" + path).AssertForbidden()
		client.WithToken(adminToken).GetJSON("/api/v1/admin/" + path).AssertOK()
	}
}

func TestCommentListsSeparatePagesAndPaginate(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	otherAuthor := client.Create(factories.User)
	admin := client.Create(factories.User, func(user *models.User) { user.Role = "admin" })
	firstPage := client.Create(factories.Page, func(page *models.Page) { page.URL = "https://example.github.io/first" })
	secondPage := client.Create(factories.Page, func(page *models.Page) { page.URL = "https://example.github.io/second" })
	client.CreateMany(21, factories.Comment.For("user", author).For("page", firstPage),
		func(comment *models.Comment) { comment.Status = "approved" })
	client.Create(factories.Comment.For("user", author).For("page", firstPage),
		func(comment *models.Comment) { comment.Body = "Needs review" })
	client.Create(factories.Comment.For("user", otherAuthor).For("page", secondPage),
		func(comment *models.Comment) { comment.Status = "approved" })
	firstURL := "/api/v1/comments?page_url=" + url.QueryEscape(firstPage.URL)
	secondURL := "/api/v1/comments?page_url=" + url.QueryEscape(secondPage.URL)
	client.GetJSON(firstURL).AssertOK().AssertJSONCount("data", 20).AssertJSONPath("total", 21)
	client.GetJSON(firstURL+"&page=2").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON(secondURL).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("total", 1)

	authorToken, err := tokens.Issue(client.Context(), &author)
	if err != nil {
		t.Fatal(err)
	}
	adminToken, err := tokens.Issue(client.Context(), &admin)
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(authorToken).GetJSON("/api/v1/me/comments").AssertOK().AssertJSONPath("total", 22)
	client.WithToken(adminToken).GetJSON("/api/v1/admin/comments?page_url="+url.QueryEscape(firstPage.URL)+"&status=pending&search=Needs").
		AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.body", "Needs review")
}
