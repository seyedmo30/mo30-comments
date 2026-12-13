package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":               "testing",
			"APP_DEBUG":             "true",
			"BCRYPT_ROUNDS":         "4",
			"BROADCAST_CONNECTION":  "discard",
			"CACHE_STORE":           "memory",
			"COMMENT_ALLOWED_HOSTS": "example.github.io",
			"FEATURE_STORE":         "memory",
			"INERTIA_SSR":           "false",
			"JWT_SECRET":            "test-only-jwt-secret-at-least-32-bytes-long",
			"MAIL_MAILER":           "log",
			"OTEL_SDK_DISABLED":     "true",
			"QUEUE_CONNECTION":      "sync",
			"SEARCH_ENGINE":         "database",
			"SESSION_DRIVER":        "memory",
			"SMS_SENDER":            "log",
			"WORKFLOW_STORE":        "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
