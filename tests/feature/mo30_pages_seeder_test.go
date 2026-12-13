package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestMo30PagesSeederCanRunAgain(t *testing.T) {
	client := tests.New(t)
	client.Seed("mo30-pages")
	client.AssertDatabaseCount("pages", 76)
	client.AssertDatabaseHas("pages", db.Values{"url": "https://www.mo30.ir/devlog/"})
	client.AssertDatabaseHas("pages", db.Values{"url": "https://www.mo30.ir/devlog/golang-conventional-package-/"})
	client.AssertDatabaseHas("pages", db.Values{"url": "https://www.mo30.ir/devlog/terminology/"})
	client.Seed("mo30-pages")
	client.AssertDatabaseCount("pages", 76)
}
