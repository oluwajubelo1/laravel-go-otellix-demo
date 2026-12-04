package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/openai/openai-go/option"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/oluwajubelo1/otellix/providers"
	"github.com/oluwajubelo1/otellix/providers/openai"

	"app/fakellm"
)

// Services holds what the demo's handlers share.
type Services struct {
	// LLM answers questions: OpenAI when OPENAI_API_KEY is set, and the
	// demo's fake model when it isn't.
	LLM providers.Provider
	// Model is the model that questions go to, which sets what they cost.
	Model string
	// Fake reports whether LLM is the fake model.
	Fake bool
	// Budget describes each user's budget for the page, such as "$0.01 a
	// day", or is empty when there's none. Otellix reads the same settings
	// to enforce it.
	Budget string
}

// New builds the services from .env.
func New(env *config.Env, app *laravel.App) Services {
	s := Services{
		Model:  env.String("DEMO_MODEL", "gpt-4o"),
		Budget: budget(env.Value("OTELLIX_USER_LIMIT", 0.0, parseFloat), env.String("OTELLIX_BUDGET_WINDOW", "24h")),
	}

	if key := env.String("OPENAI_API_KEY", ""); key != "" {
		s.LLM = openai.New(option.WithAPIKey(key))

		return s
	}

	s.LLM = fakellm.Model{Delay: env.Value("DEMO_FAKE_DELAY", 15*time.Millisecond, time.ParseDuration)}
	s.Fake = true

	return s
}

// From returns the services from ctx, such as a request.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// USD formats an amount in US dollars to a hundredth of a cent, such as
// $0.0023, or to the cent when that's all it needs, such as $0.01.
func USD(amount float64) string {
	s := strconv.FormatFloat(amount, 'f', 4, 64)
	for len(s) > len("0.00") && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}

	return "$" + s
}

// budget describes a limit for a window, as OTELLIX_BUDGET_WINDOW sets it.
func budget(limit float64, window string) string {
	if limit <= 0 {
		return ""
	}

	switch window {
	case "day":
		return USD(limit) + " a day"
	case "month":
		return USD(limit) + " a month"
	}

	d, err := time.ParseDuration(window)
	switch {
	case err != nil:
		return USD(limit) + " per budget window"
	case d%time.Hour == 0:
		return fmt.Sprintf("%s every %d hours", USD(limit), d/time.Hour)
	case d%time.Minute == 0:
		return fmt.Sprintf("%s every %d minutes", USD(limit), d/time.Minute)
	}

	return fmt.Sprintf("%s every %s", USD(limit), d)
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}
