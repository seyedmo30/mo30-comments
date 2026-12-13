package services

import (
	"context"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	AutoPublish      bool
	AutoPublishHours int
}

func New(env *config.Env, app *laravel.App) Services {
	hours, err := strconv.Atoi(env.String("COMMENT_AUTO_PUBLISH_AFTER_HOURS", "24"))
	if err != nil || hours < 1 {
		hours = 24
	}
	return Services{AutoPublish: strings.ToLower(env.String("COMMENT_AUTO_PUBLISH_ENABLED", "true")) == "true", AutoPublishHours: hours}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
