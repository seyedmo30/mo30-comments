package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/support/tokens"
	"app/tests"
)

func TestVerificationRequiresEmailOwnership(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	token, err := tokens.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/v1/auth/verification", nil).AssertUnauthorized()
	client.WithToken(token).PostJSON("/api/v1/auth/verification", nil).AssertOK()
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI() + "tampered").AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
	client.Get(link.RequestURI()).AssertOK()
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
	client.WithToken(token).GetJSON("/api/v1/auth/me").AssertOK().AssertJSONPath("email", user.Email)
}

func TestOnlyAdminsCanRequestAnotherUsersVerificationEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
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
	path := "/api/v1/admin/users/" + strconv.FormatInt(user.ID, 10) + "/verification"
	client.WithToken(userToken).PostJSON(path, nil).AssertForbidden()
	client.WithToken(adminToken).PostJSON(path, nil).AssertOK()
	if got := len(emails.Queued[auth.VerificationEmail]()); got != 1 {
		t.Fatalf("queued %d verification emails, want one", got)
	}
}
