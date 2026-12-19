package chat

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"smartenergy/internal/ai"
)

// fakeClient returns canned answers and records the questions it got.
type fakeClient struct {
	questions []string
	answer    string
	err       error
}

func (f *fakeClient) Ask(table map[string][]string, query string) (string, error) {
	f.questions = append(f.questions, query)
	return f.answer, f.err
}

// Compile-time check that the fake satisfies the interface.
var _ ai.AskClient = (*fakeClient)(nil)

func TestRunCLI(t *testing.T) {
	t.Run("answers questions and exits", func(t *testing.T) {
		client := &fakeClient{answer: "1.6 kWh (rows: 2)"}
		input := strings.NewReader("How much energy does the TV use?\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, nil, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if len(client.questions) != 1 || client.questions[0] != "How much energy does the TV use?" {
			t.Errorf("questions asked = %v", client.questions)
		}
		if !strings.Contains(out.String(), "AI: 1.6 kWh (rows: 2)") {
			t.Errorf("output missing answer:\n%s", out.String())
		}
		if !strings.Contains(out.String(), "Goodbye!") {
			t.Errorf("output missing goodbye:\n%s", out.String())
		}
	})

	t.Run("skips empty input without calling the model", func(t *testing.T) {
		client := &fakeClient{answer: "ok"}
		input := strings.NewReader("\n   \nWhat?\nquit\n")
		var out bytes.Buffer

		if err := RunCLI(client, nil, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if len(client.questions) != 1 {
			t.Errorf("expected 1 question, got %d", len(client.questions))
		}
	})

	t.Run("reports model errors and keeps chatting", func(t *testing.T) {
		client := &fakeClient{err: errors.New("ollama down")}
		input := strings.NewReader("hello\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, nil, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if !strings.Contains(out.String(), "AI error: ollama down") {
			t.Errorf("output missing error report:\n%s", out.String())
		}
	})

	t.Run("handles empty answers gracefully", func(t *testing.T) {
		client := &fakeClient{answer: "   "}
		input := strings.NewReader("gibberish question\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, nil, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if !strings.Contains(out.String(), "could not find that in the data") {
			t.Errorf("output missing graceful message:\n%s", out.String())
		}
	})
}
