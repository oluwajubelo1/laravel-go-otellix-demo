package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/fakellm"
	"app/handlers/chat"
	"app/models"
	"app/tests"
)

func TestGuestsChooseAUserToSignInAs(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertSee("Sign in as").AssertSeeInOrder("Ada", "Grace", "Alan")
}

func TestSigningInAsAUser(t *testing.T) {
	client := tests.New(t)
	ada := models.Demo[0]

	client.Post("/sign-in/1", nil).AssertRedirect("/").AssertAuthenticatedAs(&ada)
}

func TestSigningOut(t *testing.T) {
	client := tests.New(t)
	ada := models.Demo[0]

	client.ActingAs(&ada).Post("/sign-out", nil).AssertRedirect("/").AssertGuest()
}

func TestTheSignedInUserCanAsk(t *testing.T) {
	client := tests.New(t)
	ada := models.Demo[0]

	client.ActingAs(&ada).Get("/").AssertOK().AssertSee("Signed in as").AssertSee("$0.01 a day")
}

func TestGuestsCantAsk(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/ask", map[string]any{"question": "What is OpenTelemetry?"}).AssertStatus(401)
}

func TestQuestionsCantBeEmpty(t *testing.T) {
	client := tests.New(t)
	ada := models.Demo[0]

	client.ActingAs(&ada).PostJSON("/ask", map[string]any{"question": ""}).AssertInvalid("question")
}

func TestAnswersStreamAndAreChargedToTheUser(t *testing.T) {
	client := tests.New(t)
	ada := models.Demo[0]

	lines := ask(t, client.ActingAs(&ada), "What is OpenTelemetry?")

	if got, want := answer(lines), fakellm.Answer("OpenTelemetry"); got != want {
		t.Errorf("the answer was %q, want %q", got, want)
	}
	if last := lines[len(lines)-1]; last.Type != "done" || last.OutputTokens == 0 || last.Cost == "" {
		t.Errorf("the answer ended with %+v, want its tokens and cost", last)
	}
}

func TestAUserOverTheirBudgetIsRefusedWithoutCallingTheModel(t *testing.T) {
	client := tests.New(t)
	ada, grace := models.Demo[0], models.Demo[1]

	// An answer about bills costs about a fifth of Ada's budget, and Otellix
	// sends a question only when her budget can cover a 500-token answer, so
	// she's refused within five.
	for range 5 {
		res := client.ActingAs(&ada).PostJSON("/ask", map[string]any{"question": "Why do LLM bills surprise people?"})
		if res.Status != 429 {
			res.AssertOK()
			continue
		}

		var refusal chat.Line
		if err := json.Unmarshal([]byte(res.Body), &refusal); err != nil {
			t.Fatalf("the refusal isn't JSON: %v", err)
		}
		if refusal.Type != "refused" || refusal.Limit != "$0.01" || refusal.ResetsAt == nil {
			t.Errorf("the refusal was %+v, want Ada's spend, limit and reset", refusal)
		}
		if res.Header.Get("Retry-After") == "" {
			t.Error("the refusal has no Retry-After header")
		}

		// Grace's budget is her own.
		if last := ask(t, client.ActingAs(&grace), "Why do LLM bills surprise people?"); last[len(last)-1].Type != "done" {
			t.Errorf("Grace's answer ended with %+v, want it to be done", last[len(last)-1])
		}

		return
	}

	t.Fatal("Ada was never refused")
}

func TestALongAnswerIsCutOffWhenTheBudgetRunsOut(t *testing.T) {
	client := tests.New(t)
	ada := models.Demo[0]

	ask(t, client.ActingAs(&ada), "Why do LLM bills surprise people?")
	ask(t, client.ActingAs(&ada), "Why do LLM bills surprise people?")
	lines := ask(t, client.ActingAs(&ada), "Tell me a long story")

	last := lines[len(lines)-1]
	if last.Type != "cutoff" || last.Spent == "" || last.Limit != "$0.01" {
		t.Fatalf("the story ended with %+v, want it cut off", last)
	}
	story := fakellm.Answer("long story")
	if got := answer(lines); len(got) == 0 || len(got) >= len(story) || !strings.HasPrefix(story, got) {
		t.Errorf("the story was cut off after %d of its %d bytes, want part way", len(got), len(story))
	}
}

// ask asks a question as the client's user, and returns the lines of the
// answer.
func ask(t *testing.T, client *laraveltest.Client, question string) []chat.Line {
	t.Helper()

	res := client.PostJSON("/ask", map[string]any{"question": question}).AssertOK()

	var lines []chat.Line
	for text := range strings.SplitSeq(strings.TrimSpace(res.Body), "\n") {
		var line chat.Line
		if err := json.Unmarshal([]byte(text), &line); err != nil {
			t.Fatalf("the answer has a line that isn't JSON, %q: %v", text, err)
		}
		lines = append(lines, line)
	}

	return lines
}

// answer joins the tokens of an answer's lines.
func answer(lines []chat.Line) string {
	var b strings.Builder
	for _, line := range lines {
		if line.Type == "token" {
			b.WriteString(line.Text)
		}
	}

	return b.String()
}
