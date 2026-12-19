package ai

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateSendsSystemMessage(t *testing.T) {
	var request string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		request = string(body)
		w.Write([]byte(`{"choices":[{"message":{"content":"tip"}}]}`))
	}))
	defer server.Close()

	client := &OllamaClient{BaseURL: server.URL, Model: "test-model", Client: server.Client()}

	out, err := client.Generate("write energy-saving tips")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if out != "tip" {
		t.Errorf("Generate() = %q", out)
	}
	if !strings.Contains(request, `"role":"system"`) || !strings.Contains(request, `"content":"write energy-saving tips"`) {
		t.Errorf("request does not carry the prompt as a system message:\n%s", request)
	}
	if !strings.Contains(request, `"role":"user"`) {
		t.Errorf("request is missing the user confirmation:\n%s", request)
	}
}

func TestBuildMessages(t *testing.T) {
	table := map[string][]string{
		"Appliance": {"TV", "Fridge"},
		"Energy":    {"0.8", "1.2"},
	}

	msgs := BuildMessages(table, "How much energy does the TV use?")

	if len(msgs) != 2 {
		t.Fatalf("BuildMessages() returned %d messages, expected 2", len(msgs))
	}
	if msgs[0].Role != "system" || msgs[1].Role != "user" {
		t.Errorf("unexpected roles: %q, %q", msgs[0].Role, msgs[1].Role)
	}
	if !strings.Contains(msgs[0].Content, "Appliance, Energy") {
		t.Errorf("system prompt does not contain sorted headers:\n%s", msgs[0].Content)
	}
	if !strings.Contains(msgs[0].Content, "TV,0.8") {
		t.Errorf("system prompt does not contain the table rows:\n%s", msgs[0].Content)
	}
	if msgs[1].Content != "How much energy does the TV use?" {
		t.Errorf("user message = %q", msgs[1].Content)
	}
}

func TestAsk(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantAnswer string
		wantErr    bool
	}{
		{
			name:       "successful answer",
			status:     http.StatusOK,
			body:       `{"choices":[{"message":{"content":"1.6 kWh\nRows used: 2"}}]}`,
			wantAnswer: "1.6 kWh\nRows used: 2",
		},
		{
			name:    "server error returns a clear error",
			status:  http.StatusInternalServerError,
			body:    "boom",
			wantErr: true,
		},
		{
			name:    "empty choices returns an error",
			status:  http.StatusOK,
			body:    `{"choices":[]}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/chat/completions" {
					t.Errorf("unexpected request path %q", r.URL.Path)
				}
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := &OllamaClient{
				BaseURL: server.URL,
				Model:   "test-model",
				Client:  server.Client(),
			}

			got, err := client.Ask(map[string][]string{"Appliance": {"TV"}}, "How much?")

			if (err != nil) != tt.wantErr {
				t.Fatalf("Ask() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.wantAnswer {
				t.Errorf("Ask() = %q, expected %q", got, tt.wantAnswer)
			}
		})
	}
}
