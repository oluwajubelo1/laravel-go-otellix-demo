package listeners

import (
	"context"
	"log/slog"

	otellixlaravel "github.com/oluwajubelo1/otellix/integrations/laravelgo"

	"app/services"
)

// LogBudgetExceeded logs each LLM call that goes over a budget. Otellix's
// package dispatches BudgetExceeded when it refuses a call, or cuts a stream
// off, because the user's budget can't cover it.
func LogBudgetExceeded(ctx context.Context, e otellixlaravel.BudgetExceeded) error {
	slog.WarnContext(ctx, "An LLM call went over a budget.",
		"user", e.UserID,
		"spent", services.USD(e.CurrentSpend),
		"limit", services.USD(e.Limit),
		"action", e.Action.String(),
	)

	return nil
}
