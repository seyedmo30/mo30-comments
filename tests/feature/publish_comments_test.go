package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPendingCommentsPublishAtTheDeadlineOnlyOnce(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	old := client.Create(factories.Comment)
	rejected := client.Create(factories.Comment, func(comment *models.Comment) { comment.Status = "rejected" })

	client.Travel(time.Hour)
	recent := client.Create(factories.Comment)
	client.Travel(23 * time.Hour)

	published, err := actions.PublishPendingComments(client.Context(), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if published != 1 {
		t.Fatalf("published %d comments, want one", published)
	}
	client.AssertDatabaseHas("comments", db.Values{"id": old.ID, "status": "approved"})
	client.AssertDatabaseHas("comments", db.Values{"id": recent.ID, "status": "pending", "published_at": nil})
	client.AssertDatabaseHas("comments", db.Values{"id": rejected.ID, "status": "rejected", "published_at": nil})
	updated, err := model.Find[models.Comment](client.Context(), old.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PublishedAt == nil {
		t.Fatal("approved comment has no publication time")
	}

	published, err = actions.PublishPendingComments(client.Context(), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if published != 0 {
		t.Fatalf("second run published %d comments, want none", published)
	}
}
