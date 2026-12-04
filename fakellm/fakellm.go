// Package fakellm is a stand-in for OpenAI that needs no API key, so the demo
// runs without one.
package fakellm

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/oluwajubelo1/otellix"
	"github.com/oluwajubelo1/otellix/providers"
)

// Model streams canned answers a token at a time, in pieces of about four
// characters. After the last token, it reports the answer's usage on an
// event of its own, as OpenAI does. So Otellix prices it as the OpenAI model
// it's asked for, and tracks and limits it as it would a real one.
type Model struct {
	// Delay is the pause before each token, so that answers stream as a
	// model's do.
	Delay time.Duration
}

// Name names the model's provider, which Otellix prices its calls by.
func (Model) Name() string {
	return "openai"
}

// Call answers all at once.
func (Model) Call(ctx context.Context, params providers.CallParams) (providers.CallResult, error) {
	answer := Answer(question(params))

	return providers.CallResult{
		InputTokens:  inputTokens(params),
		OutputTokens: int64(len(Tokens(answer))),
		Model:        params.Model,
		RawResponse:  answer,
	}, nil
}

// Stream answers a token at a time.
func (m Model) Stream(ctx context.Context, params providers.CallParams) (providers.Stream, error) {
	tokens := Tokens(Answer(question(params)))

	return &stream{
		ctx:    ctx,
		delay:  m.Delay,
		tokens: tokens,
		usage: providers.StreamEvent{
			InputTokens:  inputTokens(params),
			OutputTokens: int64(len(tokens)),
		},
	}, nil
}

type stream struct {
	ctx    context.Context
	delay  time.Duration
	tokens []string
	usage  providers.StreamEvent
	sent   int  // how many tokens Recv has returned
	done   bool // whether Recv has returned the usage
}

func (s *stream) Recv() (providers.StreamEvent, error) {
	if s.sent < len(s.tokens) {
		if s.delay > 0 {
			select {
			case <-s.ctx.Done():
				return providers.StreamEvent{}, s.ctx.Err()
			case <-time.After(s.delay):
			}
		}
		s.sent++

		return providers.StreamEvent{Token: s.tokens[s.sent-1]}, nil
	}

	if !s.done {
		s.done = true

		return s.usage, nil
	}

	return providers.StreamEvent{}, io.EOF
}

func (s *stream) Close() error {
	return nil
}

// Tokens splits text into pieces of about four characters, as a model's
// tokens are, with each space starting a new piece.
func Tokens(text string) []string {
	var tokens []string
	var token []rune
	for _, r := range text {
		if len(token) > 0 && (r == ' ' || r == '\n' || len(token) == 4) {
			tokens = append(tokens, string(token))
			token = token[:0]
		}
		token = append(token, r)
	}
	if len(token) > 0 {
		tokens = append(tokens, string(token))
	}

	return tokens
}

// question returns the last thing the user asked.
func question(params providers.CallParams) string {
	for i := len(params.Messages) - 1; i >= 0; i-- {
		if params.Messages[i].Role == "user" {
			return params.Messages[i].Content
		}
	}

	return ""
}

// inputTokens estimates the tokens in the prompt, as a real model would count
// them.
func inputTokens(params providers.CallParams) int64 {
	tokens := otellix.EstimateTokens(params.SystemPrompt)
	for _, message := range params.Messages {
		tokens += otellix.EstimateTokens(message.Content)
	}

	return tokens
}

// Answer returns the fake model's answer to a question.
func Answer(question string) string {
	q := strings.ToLower(question)

	switch {
	case strings.Contains(q, "long") || strings.Contains(q, "story") || strings.Contains(q, "essay"):
		return longStory
	case strings.Contains(q, "opentelemetry") || strings.Contains(q, "otel") || strings.Contains(q, "trace") || strings.Contains(q, "tracing"):
		return openTelemetry
	case strings.Contains(q, "bill") || strings.Contains(q, "cost") || strings.Contains(q, "budget") ||
		strings.Contains(q, "spend") || strings.Contains(q, "price") || strings.Contains(q, "otellix"):
		return bills
	}

	return fake
}

const fake = `I'm the demo's fake model, so I can't really answer that. To get real answers, set OPENAI_API_KEY in .env and restart the app.

I can still show you what Otellix does. Before I wrote a word, it estimated what this answer would cost, and checked that your budget could cover it. As I stream these words, it counts them, and if they run past what's left of your budget, it cuts me off. When I finish, I report my real usage, as OpenAI does, and Otellix charges it to you.

Ask me about OpenTelemetry or LLM bills. Or, once you've asked a couple of questions, ask me for a long story, and watch your budget run out part way through it.`

const openTelemetry = `OpenTelemetry is an open standard for collecting traces, metrics and logs from your software, so you can see what it does without tying yourself to one vendor's tools.

A trace follows one piece of work, such as a web request, through everything it touches. Each step is a span, with a start, an end, and attributes that describe it. When this app answers you, Laravel Go starts a span for the request, and Otellix adds an llm.call span inside it, with the model, the tokens, the cost, and who it was charged to.

Send those spans to any OpenTelemetry backend, such as Jaeger, Grafana Tempo or Honeycomb, and you can see which users, features and prompts cost you the most, request by request.`

const bills = `LLM bills surprise people because they grow with usage that nobody sees until the invoice arrives. One user who pastes in a long document, a retry loop that never stops, or a bot stuck talking to itself can cost more in a night than everyone else does in a month.

Otellix stops that before it happens. Before each call, it estimates the cost and checks it against the user's budget. If the call doesn't fit, it's refused, and this app answers 429 Too Many Requests without calling the model. While an answer streams, Otellix counts its tokens, and if the answer runs past what the budget can still cover, it cuts the stream off.

Every call is charged to the signed-in user, so you can see who spends what with otellix:spend.`

const longStory = `Here's a long story, as you asked. It's about a weekend that a small team would rather forget.

On a Friday afternoon, a startup shipped a support chatbot. It answered questions about deliveries, refunds and opening hours, and the team was proud of it. They had tested it all week. It was polite, it was quick, and it cost a few cents a day. At six o'clock, everyone went home.

At nine, a customer asked the bot to summarise a spreadsheet of every order she had placed in three years. The bot did its best. The spreadsheet was enormous, so the summary was enormous too, and the customer, who wanted it shorter, pasted the summary back in and asked again. Then she asked again. Somewhere around the fortieth summary, she wrote a small script to keep asking for her, and went to bed.

The script didn't sleep. Every few seconds, it sent the bot a fresh copy of three years of orders, and every few seconds, the bot read every line and wrote back a long, careful answer. Each answer cost a little. Together, they cost a lot. Nobody noticed, because nobody was watching. The dashboards that would have shown the spike were on the list of things to build next month.

On Saturday morning, the bot was still going. It had stopped making sense hours earlier, since the script was now feeding it its own replies, but it kept answering, because that's what it had been built to do. On Saturday afternoon, a second customer found the same trick, and the bill began to climb twice as fast.

On Sunday, the provider's billing system sent an email to an address that only the founder checked, and she was at a wedding. The email said that the account had passed its usual monthly spend. It didn't say by how much. By Sunday night, it had passed it many times over.

On Monday morning, the founder opened her laptop, saw the invoice, and closed her laptop again. Then she opened it, because closing it hadn't helped. The weekend had cost more than the team's entire budget for the quarter. The provider was sympathetic, and the bill was still due.

The fix took an afternoon. The team gave every user a daily budget for the bot, a few cents each, which was more than any real customer had ever needed. They checked each request against it before it reached the model, so a user who had spent their budget got a friendly message instead of another answer. They counted tokens as each answer streamed, and stopped any answer that ran past what the user had left. And they charged every call to the person who made it, so the next time something strange happened, they could see who, what and when in a single query, instead of reading an invoice.

The customer with the script came back on Tuesday. Her first request went through. Her second was refused, politely, with a note saying when her budget would reset. She wrote to support to complain, and support, now a human who had slept well, sent her the summary by email.

The team still talks about that weekend. They don't talk about the bill, because the founder asked them not to. They talk about how little it took to make sure it never happened again: a budget for each user, a check before every call, and a count that keeps going while the answer streams. That's all this demo does, and if you've read this far, you've just watched it happen.`
