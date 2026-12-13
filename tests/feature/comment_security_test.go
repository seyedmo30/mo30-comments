package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/support/tokens"
	"app/tests"
)

const commentPageURL = "https://example.github.io/post"

func TestCommentLimitsApplyAcrossIPsAndUsers(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	third := client.Create(factories.User)
	firstToken, err := tokens.Issue(client.Context(), &first)
	if err != nil {
		t.Fatal(err)
	}
	secondToken, err := tokens.Issue(client.Context(), &second)
	if err != nil {
		t.Fatal(err)
	}
	thirdToken, err := tokens.Issue(client.Context(), &third)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		ip := "198.51.100.10"
		if i%2 == 1 {
			ip = "198.51.100.11"
		}
		client.WithIP(ip).WithToken(firstToken).PostJSON("/api/v1/comments", map[string]any{
			"page_url": commentPageURL, "body": "User limited comment",
		}).AssertCreated()
		client.Travel(21 * time.Second)
	}
	client.WithIP("198.51.100.10").WithToken(firstToken).PostJSON("/api/v1/comments", map[string]any{
		"page_url": commentPageURL, "body": "Too many from one user",
	}).AssertTooManyRequests()

	for i := 0; i < 16; i++ {
		token := secondToken
		if i >= 8 {
			token = thirdToken
		}
		client.WithIP("203.0.113.10").WithToken(token).PostJSON("/api/v1/comments", map[string]any{
			"page_url": commentPageURL, "body": "IP limited comment",
		}).AssertCreated()
		client.Travel(21 * time.Second)
	}
	client.WithIP("203.0.113.10").WithToken(thirdToken).PostJSON("/api/v1/comments", map[string]any{
		"page_url": commentPageURL, "body": "Too many from one IP",
	}).AssertTooManyRequests()
}

func TestRegistrationIgnoresUntrustedForwardedIP(t *testing.T) {
	client := tests.New(t)
	client.WithIP("198.51.100.7").WithHeader("X-Forwarded-For", "203.0.113.99").
		PostJSON("/api/v1/auth/register", map[string]any{
			"name": "Taylor", "email": "taylor@example.com", "password": "correct-password",
		}).AssertCreated()
	client.AssertDatabaseHas("users", db.Values{
		"email": "taylor@example.com", "registration_ip": "198.51.100.7",
	})
}

func TestPublicCommentsStayJSONAndCORSUsesAllowedOrigins(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CORS_ALLOWED_ORIGINS": "https://example.github.io",
	}))
	author := client.Create(factories.User)
	page := client.Create(factories.Page, func(page *models.Page) { page.URL = commentPageURL })
	client.Create(factories.Comment.For("user", author).For("page", page), func(comment *models.Comment) {
		comment.Body = "<script>alert(1)</script>"
		comment.Status = "approved"
	})
	path := "/api/v1/comments?page_url=" + url.QueryEscape(commentPageURL)
	client.WithHeader("Origin", "https://example.github.io").GetJSON(path).
		AssertOK().AssertHeader("Access-Control-Allow-Origin", "https://example.github.io").
		AssertJSONPath("data.0.body", "<script>alert(1)</script>").
		AssertJSONMissingPath("data.0.email").AssertJSONMissingPath("data.0.ip_address")
	client.WithHeader("Origin", "https://untrusted.example").GetJSON(path).
		AssertOK().AssertHeaderMissing("Access-Control-Allow-Origin")
}
