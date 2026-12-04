package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New builds the application for a test. Whatever .env says, the fake model
// answers, without pausing between words, and each user may spend $0.01 a
// day, priced as gpt-4o.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":               "testing",
			"APP_DEBUG":             "true",
			"CACHE_STORE":           "memory",
			"OTEL_SDK_DISABLED":     "true",
			"SESSION_DRIVER":        "memory",
			"OPENAI_API_KEY":        "",
			"DEMO_MODEL":            "gpt-4o",
			"DEMO_FAKE_DELAY":       "0s",
			"OTELLIX_USER_LIMIT":    "0.01",
			"OTELLIX_BUDGET_WINDOW": "day",
			"OTELLIX_BUDGET_STORE":  "memory",
		}),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
