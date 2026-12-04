package chat

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"strconv"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/oluwajubelo1/otellix"
	otellixlaravel "github.com/oluwajubelo1/otellix/integrations/laravelgo"
	"github.com/oluwajubelo1/otellix/providers"

	"app/models"
	"app/services"
)

// Page is what the chat page shows.
type Page struct {
	// User is the signed-in user, or nil for a guest.
	User *models.User
	// Users are the users a guest can sign in as.
	Users []models.User
	// Model is the model that answers.
	Model string
	// Fake reports whether the answers come from the demo's fake model.
	Fake bool
	// Budget describes each user's budget, such as "$0.01 a day".
	Budget string
}

// Show renders the chat page.
func Show(r *web.Request) *web.Response {
	s := services.From(r)

	return web.View("chat", Page{
		User:   r.User[models.User](),
		Users:  models.Demo,
		Model:  s.Model,
		Fake:   s.Fake,
		Budget: s.Budget,
	})
}

// Question is what a user asks.
type Question struct {
	Question string `json:"question"`
}

// Rules validates the question.
func (q *Question) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Question, rule.Required, rule.Max(500)),
	)
}

// Line is a line of the answer that Ask streams as newline-delimited JSON,
// or the 429 response's body when the model isn't called.
type Line struct {
	// Type says what the line is:
	//   - "token", a piece of the answer, in Text;
	//   - "done", once the answer is complete, with its tokens and cost;
	//   - "cutoff", when the user's budget ran out part way through;
	//   - "refused", when the user's budget can't cover the question, so the
	//     model wasn't called;
	//   - "error", when the model failed, with a message in Text.
	Type         string     `json:"type"`
	Text         string     `json:"text,omitzero"`
	InputTokens  int64      `json:"input_tokens,omitzero"`
	OutputTokens int64      `json:"output_tokens,omitzero"`
	Cost         string     `json:"cost,omitzero"`
	Spent        string     `json:"spent,omitzero"`
	Limit        string     `json:"limit,omitzero"`
	ResetsAt     *time.Time `json:"resets_at,omitzero"`
}

// Ask streams the model's answer to the signed-in user's question.
//
// Otellix charges the answer to the user. Before it calls the model, it
// checks that the user's budget can cover the answer, and it cuts the
// answer off if it runs past what the budget can still cover.
func Ask(r *web.Request) *web.Response {
	q, err := r.Validate[Question]()
	if err != nil {
		return web.Fail(err)
	}

	s := services.From(r)
	user := r.User[models.User]()

	stream, err := otellixlaravel.TraceStream(r, s.LLM, providers.CallParams{
		Model:        s.Model,
		SystemPrompt: "You're a helpful assistant. Answer in three short paragraphs at most, unless you're asked for something long.",
		Messages:     []providers.Message{{Role: "user", Content: q.Question}},
	})
	if err != nil {
		// The user's budget can't cover the question, so the model wasn't
		// called. The error is a 429 that holds what they've spent.
		if exceeded, ok := errors.AsType[*otellix.BudgetExceededError](err); ok {
			return web.JSON(overBudget("refused", exceeded)).
				WithStatus(429).
				WithHeader("Retry-After", retryAfter(exceeded.ResetAt))
		}

		return web.Fail(err)
	}

	return web.Stream(func(w io.Writer) error {
		defer func() { _ = stream.Close() }()

		send := json.NewEncoder(w)
		var usage providers.CallResult
		for {
			event, err := stream.Recv()

			// Providers report usage as running totals, on any event.
			if event.InputTokens > 0 {
				usage.InputTokens = event.InputTokens
			}
			if event.OutputTokens > 0 {
				usage.OutputTokens = event.OutputTokens
			}
			if event.Token != "" {
				if err := send.Encode(Line{Type: "token", Text: event.Token}); err != nil {
					return err // the browser has gone
				}
			}

			if err == nil {
				continue
			}

			if errors.Is(err, io.EOF) {
				cost := otellix.CalculateCost(s.LLM.Name(), s.Model, usage)
				slog.InfoContext(r, "Answered a question.",
					"user", user.Name,
					"model", s.Model,
					"input_tokens", usage.InputTokens,
					"output_tokens", usage.OutputTokens,
					"cost", services.USD(cost),
				)

				return send.Encode(Line{
					Type:         "done",
					InputTokens:  usage.InputTokens,
					OutputTokens: usage.OutputTokens,
					Cost:         services.USD(cost),
				})
			}

			// The answer ran past what the user's budget could still cover,
			// so Otellix cut it off.
			if exceeded, ok := errors.AsType[*otellix.BudgetExceededError](err); ok {
				return send.Encode(overBudget("cutoff", exceeded))
			}

			// The response's status has gone, so tell the browser here, and
			// return the error for Laravel to report.
			_ = send.Encode(Line{Type: "error", Text: "The model couldn't answer. The application's log says why."})

			return err
		}
	}).WithHeader("Content-Type", "application/x-ndjson")
}

// overBudget describes a budget that ran out.
func overBudget(kind string, exceeded *otellix.BudgetExceededError) Line {
	resetsAt := exceeded.ResetAt

	return Line{
		Type:     kind,
		Spent:    services.USD(exceeded.CurrentSpend),
		Limit:    services.USD(exceeded.Limit),
		ResetsAt: &resetsAt,
	}
}

// retryAfter returns the seconds until a budget resets, for a Retry-After
// header.
func retryAfter(resetAt time.Time) string {
	return strconv.Itoa(max(1, int(math.Ceil(time.Until(resetAt).Seconds()))))
}
