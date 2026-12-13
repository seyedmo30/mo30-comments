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
	JWTSecret        string
	JWTIssuer        string
	JWTAudience      string
	JWTMinutes       int
	CommentHosts     []string
	IPRetentionDays  int
}

func New(env *config.Env, app *laravel.App) Services {
	hours, err := strconv.Atoi(env.String("COMMENT_AUTO_PUBLISH_AFTER_HOURS", "24"))
	if err != nil || hours < 1 {
		hours = 24
	}
	minutes, err := strconv.Atoi(env.String("JWT_EXPIRATION_MINUTES", "60"))
	if err != nil || minutes < 1 {
		minutes = 60
	}
	retentionDays, err := strconv.Atoi(env.String("IP_RETENTION_DAYS", "30"))
	if err != nil || retentionDays < 1 || retentionDays > 36500 {
		retentionDays = 30
	}
	return Services{
		AutoPublish:      strings.ToLower(env.String("COMMENT_AUTO_PUBLISH_ENABLED", "true")) == "true",
		AutoPublishHours: hours,
		JWTSecret:        env.String("JWT_SECRET", ""),
		JWTIssuer:        env.String("JWT_ISSUER", env.String("APP_URL", "http://localhost:8000")),
		JWTAudience:      env.String("JWT_AUDIENCE", "quartz-comments"),
		JWTMinutes:       minutes,
		CommentHosts:     strings.Split(strings.ToLower(env.String("COMMENT_ALLOWED_HOSTS", "")), ","),
		IPRetentionDays:  retentionDays,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
