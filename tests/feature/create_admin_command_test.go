package feature_test

import (
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestCreateAdminCommandCreatesAnAccountWithAHashedPassword(t *testing.T) {
	client := tests.New(t)
	client.Command("admins:create",
		laraveltest.Answer("Administrator name", "Taylor"),
		laraveltest.Answer("Administrator email", "TAYLOR@EXAMPLE.COM"),
		laraveltest.Answer("Administrator password", "strong-password"),
		laraveltest.Answer("Confirm password", "strong-password"),
	).AssertSuccessful().AssertErrorOutputMissing("strong-password")

	user, err := model.Query[models.User]().Where("email", "=", "taylor@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != "admin" || !hash.Check("strong-password", user.Password) {
		t.Fatal("expected an administrator with a hashed password")
	}
}

func TestCreateAdminCommandRejectsMismatchedPasswords(t *testing.T) {
	client := tests.New(t)
	client.Command("admins:create",
		laraveltest.Answer("Administrator name", "Taylor"),
		laraveltest.Answer("Administrator email", "taylor@example.com"),
		laraveltest.Answer("Administrator password", "strong-password"),
		laraveltest.Answer("Confirm password", "different-password"),
	).AssertFailed()
	client.AssertDatabaseCount("users", 0)
}
