package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestTheDashboardPageRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("autoPublishHours", 24)
}
