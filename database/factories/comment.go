package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Page = factory.New(func(fake *factory.Faker) models.Page {
	return models.Page{URL: fake.Unique().URL()}
})

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Sentence(), Status: "pending"}
}).For("user", User).For("page", Page)
