package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/tests"
)

type authResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

func TestRegistrationCreatesARegularUserAndToken(t *testing.T) {
	client := tests.New(t)
	registered := client.PostJSON("/api/v1/auth/register", map[string]any{
		"name": "Taylor", "email": "Taylor@Example.com", "password": "correct-password", "role": "admin",
	}).AssertCreated().JSON[authResponse]()
	if registered.Token == "" || registered.User.Role != "user" || registered.User.Email != "taylor@example.com" {
		t.Fatalf("unexpected registration response: %+v", registered.User)
	}
	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "role": "user"})
	client.WithToken(registered.Token).GetJSON("/api/v1/auth/me").
		AssertOK().AssertJSONPath("email", "taylor@example.com").AssertJSONMissingPath("password")
	client.PostJSON("/api/v1/auth/register", map[string]any{
		"name": "Another", "email": "TAYLOR@example.com", "password": "correct-password",
	}).AssertUnprocessable()
}

func TestLoginRequiresValidCredentialsAndIssuesAToken(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/v1/auth/register", map[string]any{
		"name": "Taylor", "email": "taylor@example.com", "password": "correct-password",
	}).AssertCreated()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": "taylor@example.com", "password": "wrong-password",
	}).AssertUnauthorized()
	login := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": "TAYLOR@example.com", "password": "correct-password",
	}).AssertOK().JSON[authResponse]()
	if login.Token == "" {
		t.Fatal("expected a login token")
	}
	client.WithToken(login.Token).GetJSON("/api/v1/auth/me").AssertOK().AssertJSONPath("id", login.User.ID)
}

func TestProfileRejectsMissingInvalidAndExpiredTokens(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/v1/auth/me").AssertUnauthorized()
	client.WithToken("invalid-token").GetJSON("/api/v1/auth/me").AssertUnauthorized()
	registered := client.PostJSON("/api/v1/auth/register", map[string]any{
		"name": "Taylor", "email": "taylor@example.com", "password": "correct-password",
	}).AssertCreated().JSON[authResponse]()
	client.Travel(61 * time.Minute)
	client.WithToken(registered.Token).GetJSON("/api/v1/auth/me").AssertUnauthorized()
}
