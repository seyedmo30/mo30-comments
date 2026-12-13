package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPruneIPsClearsExpiredAddressesAndKeepsRecentOnes(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	oldIP := "192.0.2.10"
	oldUser := client.Create(factories.User, func(user *models.User) { user.RegistrationIP = &oldIP })
	oldComment := client.Create(factories.Comment.For("user", oldUser), func(comment *models.Comment) { comment.IPAddress = &oldIP })

	client.Travel(31 * 24 * time.Hour)
	recentIP := "192.0.2.20"
	recentUser := client.Create(factories.User, func(user *models.User) { user.RegistrationIP = &recentIP })
	recentComment := client.Create(factories.Comment.For("user", recentUser), func(comment *models.Comment) { comment.IPAddress = &recentIP })

	users, comments, err := actions.PruneIPs(client.Context(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if users != 1 || comments != 1 {
		t.Fatalf("cleared %d users and %d comments, want one each", users, comments)
	}
	client.AssertDatabaseHas("users", db.Values{"id": oldUser.ID, "registration_ip": nil})
	client.AssertDatabaseHas("comments", db.Values{"id": oldComment.ID, "ip_address": nil})
	client.AssertDatabaseHas("users", db.Values{"id": recentUser.ID, "registration_ip": recentIP})
	client.AssertDatabaseHas("comments", db.Values{"id": recentComment.ID, "ip_address": recentIP})

	users, comments, err = actions.PruneIPs(client.Context(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if users != 0 || comments != 0 {
		t.Fatalf("second cleanup cleared %d users and %d comments", users, comments)
	}
}
