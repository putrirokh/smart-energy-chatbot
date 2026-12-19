package chat

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServer(t *testing.T) {
	client := &fakeClient{answer: "4.0 kWh (rows: 5)"}
	srv := httptest.NewServer(NewServer(client, nil).Handler())
	defer srv.Close()

	t.Run("health returns ok", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/health")
		if err != nil {
			t.Fatalf("GET /api/health error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, expected 200", resp.StatusCode)
		}
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode error = %v", err)
		}
		if body["status"] != "ok" {
			t.Errorf("body = %v, expected status ok", body)
		}
	})

	t.Run("chat answers a question", func(t *testing.T) {
		resp, err := http.Post(srv.URL+"/api/chat", "application/json",
			strings.NewReader(`{"question":"How much energy does the TV use?"}`))
		if err != nil {
			t.Fatalf("POST /api/chat error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, expected 200", resp.StatusCode)
		}
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode error = %v", err)
		}
		if body["answer"] != "4.0 kWh (rows: 5)" {
			t.Errorf("answer = %q", body["answer"])
		}
		if len(client.questions) != 1 || client.questions[0] != "How much energy does the TV use?" {
			t.Errorf("questions asked = %v", client.questions)
		}
	})

	t.Run("invalid JSON returns 400", func(t *testing.T) {
		resp, err := http.Post(srv.URL+"/api/chat", "application/json", strings.NewReader("not json"))
		if err != nil {
			t.Fatalf("POST error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("status = %d, expected 400", resp.StatusCode)
		}
	})

	t.Run("empty question returns 400", func(t *testing.T) {
		resp, err := http.Post(srv.URL+"/api/chat", "application/json", strings.NewReader(`{"question":"   "}`))
		if err != nil {
			t.Fatalf("POST error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("status = %d, expected 400", resp.StatusCode)
		}
	})

	t.Run("model error returns 502", func(t *testing.T) {
		failing := &fakeClient{err: errors.New("ollama down")}
		failingSrv := httptest.NewServer(NewServer(failing, nil).Handler())
		defer failingSrv.Close()

		resp, err := http.Post(failingSrv.URL+"/api/chat", "application/json", strings.NewReader(`{"question":"hi"}`))
		if err != nil {
			t.Fatalf("POST error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusBadGateway {
			t.Errorf("status = %d, expected 502", resp.StatusCode)
		}
		var body map[string]string
		json.NewDecoder(resp.Body).Decode(&body)
		if !strings.Contains(body["error"], "ollama down") {
			t.Errorf("error = %q, expected it to mention the model error", body["error"])
		}
	})

	t.Run("GET on chat endpoint returns 405", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/chat")
		if err != nil {
			t.Fatalf("GET error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, expected 405", resp.StatusCode)
		}
	})

	t.Run("unknown path returns 404", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/nope")
		if err != nil {
			t.Fatalf("GET error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("status = %d, expected 404", resp.StatusCode)
		}
	})

	t.Run("root serves the chat page", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/")
		if err != nil {
			t.Fatalf("GET / error = %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, expected 200", resp.StatusCode)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read body error = %v", err)
		}
		if !strings.Contains(string(body), "Smart Home Energy Assistant") {
			t.Errorf("page does not contain the title:\n%s", string(body))
		}
	})
}

func TestServerHistory(t *testing.T) {
	client := &fakeClient{answer: "4.0 kWh"}
	srv := httptest.NewServer(NewServer(client, nil).Handler())
	defer srv.Close()

	ask := func(q string) {
		resp, err := http.Post(srv.URL+"/api/chat", "application/json",
			strings.NewReader(`{"question":"`+q+`"}`))
		if err != nil {
			t.Fatalf("POST error = %v", err)
		}
		resp.Body.Close()
	}

	ask("first question")
	ask("second question")

	resp, err := http.Get(srv.URL + "/api/history")
	if err != nil {
		t.Fatalf("GET /api/history error = %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, expected 200", resp.StatusCode)
	}

	var history []QA
	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		t.Fatalf("decode error = %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("history length = %d, expected 2", len(history))
	}
	if history[0].Question != "first question" || history[1].Question != "second question" {
		t.Errorf("history = %+v, expected the two exchanges in order", history)
	}
	if history[0].Answer != "4.0 kWh" {
		t.Errorf("answer = %q", history[0].Answer)
	}
}
