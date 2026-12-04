# Otellix × Laravel Go demo

A [Laravel Go](https://github.com/laravel/go-framework) app where every user gets a daily budget for LLM calls. Sign in, ask questions, and watch [Otellix](https://github.com/oluwajubelo1/otellix) charge each answer to you, cut a long answer off when your budget runs out, and refuse your next question with *429 Too Many Requests*, without calling the model.

It runs with nothing but Go: no database, no Node, and no API key, since a fake model answers until you give it one.

![The demo after Ada's budget has run out: a long story cut off part way through, and her next question refused with 429 Too Many Requests](.github/screenshot.png)

## Running it

You need Go 1.27 or later.

```shell
git clone https://github.com/oluwajubelo1/laravel-go-otellix-demo.git
cd laravel-go-otellix-demo
cp .env.example .env
go run . key:generate
go run .
```

Then open http://127.0.0.1:8000.

## Things to try

Each user may spend one US cent a day, priced as gpt-4o, which buys about three short answers.

1. **Sign in as Ada, and ask why LLM bills surprise people.** The answer streams in, and under it, what it cost and who it was charged to.
2. **Ask about OpenTelemetry, then ask for a long story.** Ada's cent runs out part way through the story, and Otellix cuts it off.
3. **Ask anything else.** The app answers *429 Too Many Requests*, and says when Ada's budget resets. The model isn't called, so the question costs nothing.
4. **Sign out, and sign in as Grace.** Her budget is her own, so she can ask away.
5. **Watch the terminal.** The app logs each answer with its cost, and a listener logs each call that goes over a budget.

To start again, restart the app: the budgets live in its memory.

## How it works

The parts that matter are short:

- [`bootstrap/app.go`](bootstrap/app.go) installs Otellix's package: `Packages: []laravel.Package{otellixlaravel.New()}`.
- [`.env.example`](.env.example) sets the budget: `OTELLIX_USER_LIMIT=0.01` and `OTELLIX_BUDGET_WINDOW=day`.
- [`handlers/chat/chat.go`](handlers/chat/chat.go) streams each answer with `otellixlaravel.TraceStream(r, llm, params)`. Passing the request charges the answer to the signed-in user.
  - If their budget can't cover the question, `TraceStream` returns the refusal, and the handler answers 429 with what they've spent.
  - If the answer runs past what their budget can still cover, `Recv` returns the refusal part way, and the handler tells the browser it was cut off.
- [`listeners/log_budget_exceeded.go`](listeners/log_budget_exceeded.go) listens for Otellix's `BudgetExceeded` event, which the package dispatches for each call over a budget.

The rest is ordinary Laravel Go. The routes are in [`routes/web.go`](routes/web.go), and the page is [`resources/views/chat.html`](resources/views/chat.html). The demo's users live in memory, in [`models/user.go`](models/user.go), in place of a users table, and the fake model is in [`fakellm/fakellm.go`](fakellm/fakellm.go).

## Real answers from OpenAI

Set your key in `.env`, and restart the app:

```ini
OPENAI_API_KEY=sk-...
DEMO_MODEL=gpt-4o-mini
```

The budgets work the same way. A cent a day buys two or three short answers from gpt-4o, and dozens from gpt-4o-mini.

## Seeing who has spent what

The `otellix:spend` command lists the users who have spent the most, with what's left of their budgets. A command runs in a process of its own, so it can't see the app's memory: keep spend in Redis instead. If you don't have Redis, start it with Docker:

```shell
docker run -d -p 6379:6379 redis:7
```

Then add these lines to `.env`, restart the app, and ask a few questions:

```ini
OTELLIX_BUDGET_STORE=redis
REDIS_URL=redis://127.0.0.1:6379
```

In another terminal, run:

```shell
go run . otellix:spend
```

```
┌────────┬───────┬───────┬───────┬──────────────────────┐
│ Budget ┆ Spent ┆ Limit ┆ Left  ┆ Resets               │
╞════════╪═══════╪═══════╪═══════╪══════════════════════╡
│ user 1 ┆ $0.01 ┆ $0.01 ┆ $0.00 ┆ 2026-12-05 00:00 UTC │
└────────┴───────┴───────┴───────┴──────────────────────┘
```

With Redis, budgets survive a restart, and every server running the app shares them.

## Running the tests

```shell
go test ./...
```

The tests in [`tests/feature/chat_test.go`](tests/feature/chat_test.go) sign in, ask questions, and check that answers are charged, cut off and refused as above.

## Learn more

- [Otellix](https://github.com/oluwajubelo1/otellix), which tracks the cost of LLM calls in Go with OpenTelemetry, and enforces budgets before calls are made.
- [The Laravel Go guide](https://github.com/oluwajubelo1/otellix/blob/main/docs/laravel-go.md), which covers everything the package does: budgets per user and per project, Redis, the 429, the `BudgetExceeded` event, and tracing.
