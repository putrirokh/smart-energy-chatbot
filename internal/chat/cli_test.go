package chat

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"smartenergy/internal/ai"
)

// fakeClient returns canned answers/tips and records the prompts it got.
type fakeClient struct {
	questions []string
	answer    string
	err       error
	tip       string
	genErr    error
}

func (f *fakeClient) Ask(table map[string][]string, query string) (string, error) {
	f.questions = append(f.questions, query)
	return f.answer, f.err
}

func (f *fakeClient) Generate(prompt string) (string, error) {
	f.questions = append(f.questions, prompt)
	return f.tip, f.genErr
}

// Compile-time checks that the fake satisfies both interfaces.
var _ ai.AskClient = (*fakeClient)(nil)
var _ ai.TipGenerator = (*fakeClient)(nil)

func TestRunCLI(t *testing.T) {
	t.Run("answers questions and exits", func(t *testing.T) {
		client := &fakeClient{answer: "1.6 kWh (rows: 2)"}
		input := strings.NewReader("How much energy does the TV use?\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, client, nil, input, &out); err != nil {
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

		if err := RunCLI(client, client, nil, input, &out); err != nil {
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

		if err := RunCLI(client, client, nil, input, &out); err != nil {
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

		if err := RunCLI(client, client, nil, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if !strings.Contains(out.String(), "could not find that in the data") {
			t.Errorf("output missing graceful message:\n%s", out.String())
		}
	})

	t.Run("prints tips on the tips command", func(t *testing.T) {
		client := &fakeClient{tip: "Unplug the TV at night."}
		table := map[string][]string{
			"Appliance":          {"TV"},
			"Energy_Consumption": {"0.8"},
		}
		input := strings.NewReader("tips\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, client, table, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if !strings.Contains(out.String(), "Unplug the TV at night.") {
			t.Errorf("output missing tips:\n%s", out.String())
		}
	})

	t.Run("tips with broken table reports the error and continues", func(t *testing.T) {
		client := &fakeClient{tip: "unused"}
		input := strings.NewReader("tips\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, client, map[string][]string{"Foo": {"x"}}, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if !strings.Contains(out.String(), "could not compute statistics") {
			t.Errorf("output missing stats error:\n%s", out.String())
		}
	})

	t.Run("handles BOM-prefixed input from piped files", func(t *testing.T) {
		client := &fakeClient{tip: "Unplug the TV at night."}
		table := map[string][]string{
			"Appliance":          {"TV"},
			"Energy_Consumption": {"0.8"},
		}
		input := strings.NewReader(string(rune(0xFEFF)) + "tips\nexit\n")
		var out bytes.Buffer

		if err := RunCLI(client, client, table, input, &out); err != nil {
			t.Fatalf("RunCLI() error = %v", err)
		}
		if !strings.Contains(out.String(), "Unplug the TV at night.") {
			t.Errorf("output missing tips:\n%s", out.String())
		}
	})
}
