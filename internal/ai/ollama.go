package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// Defaults for the local Ollama server.
const (
	DefaultOllamaURL   = "http://localhost:11434"
	DefaultOllamaModel = "qwen2.5:3b-instruct"
	askTimeout         = 300 * time.Second // cold start loads the model into RAM; CPU inference on long prompts is slow
)

// chatMessage is one message in an OpenAI-compatible chat request.
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OllamaClient answers questions about a table by sending the table and
// the question to a chat model served by a local Ollama instance.
type OllamaClient struct {
	BaseURL string
	Model   string
	Client  *http.Client
}

// NewOllamaClientFromEnv builds an OllamaClient from the OLLAMA_URL and
// OLLAMA_MODEL environment variables, falling back to the defaults above.
func NewOllamaClientFromEnv() *OllamaClient {
	baseURL := os.Getenv("OLLAMA_URL")
	if baseURL == "" {
		baseURL = DefaultOllamaURL
	}

	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = DefaultOllamaModel
	}

	return &OllamaClient{
		BaseURL: baseURL,
		Model:   model,
		Client:  &http.Client{Timeout: askTimeout},
	}
}

// Ask sends the table and the question to the chat model and returns its
// answer text.
func (c *OllamaClient) Ask(table map[string][]string, query string) (string, error) {
	return c.chat(BuildMessages(table, query))
}

// Generate sends a plain instruction to the chat model and returns its
// response text. The instruction goes into the system role and a short
// confirmation into the user role: small local models follow
// system-anchored instructions far more reliably.
func (c *OllamaClient) Generate(prompt string) (string, error) {
	return c.chat([]chatMessage{
		{Role: "system", Content: prompt},
		{Role: "user", Content: "Please follow the instruction above."},
	})
}

// chat sends a list of messages to the model and returns the answer
// text of the first choice.
func (c *OllamaClient) chat(messages []chatMessage) (string, error) {
	payload := struct {
		Model       string        `json:"model"`
		Messages    []chatMessage `json:"messages"`
		Stream      bool          `json:"stream"`
		Temperature float64       `json:"temperature"`
	}{
		Model:       c.Model,
		Messages:    messages,
		Stream:      false,
		Temperature: 0, // deterministic answers: same table + question -> same response
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("could not encode request: %w", err)
	}

	url := strings.TrimRight(c.BaseURL, "/") + "/v1/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("could not build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not reach Ollama at %s (is it running?): %w", c.BaseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama returned status %d", resp.StatusCode)
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("could not decode Ollama response: %w", err)
	}
	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("Ollama returned no answer")
	}

	return strings.TrimSpace(chatResp.Choices[0].Message.Content), nil
}

// BuildMessages renders the table and the question as chat messages:
// a system message carrying the table plus the answering rules, and a
// user message carrying the question.
func BuildMessages(table map[string][]string, query string) []chatMessage {
	var sb strings.Builder
	sb.WriteString("You answer questions about a table of smart-home energy data.\n")
	sb.WriteString("Rules:\n")
	sb.WriteString("1) Answer only using the values in the table.\n")
	sb.WriteString("2) For 'total' or 'sum' questions: first list EVERY matching row with its value (including rows where Status is Off), then add them step by step and give the final sum.\n")
	sb.WriteString("3) Always show which rows you used.\n")
	sb.WriteString("4) If the answer is not in the table, say you could not find it in the data.\n")
	sb.WriteString("5) Be concise.\n")
	sb.WriteString("\nExample of a correct total:\n")
	sb.WriteString("Rows: Lamp,1.0,On and Lamp,2.0,Off. Question: 'How much energy does the Lamp use in total?'\n")
	sb.WriteString("Answer: Rows used: Lamp 1.0 (On) + Lamp 2.0 (Off). Total: 1.0 + 2.0 = 3.0.\n")
	sb.WriteString("\nTable columns: ")
	sb.WriteString(strings.Join(sortedHeaders(table), ", "))
	sb.WriteString("\nRows:\n")
	for _, row := range tableRows(table) {
		sb.WriteString(row)
		sb.WriteString("\n")
	}

	return []chatMessage{
		{Role: "system", Content: sb.String()},
		{Role: "user", Content: query},
	}
}

// sortedHeaders returns the table's column headers in a stable order, so
// the prompt is deterministic between calls.
func sortedHeaders(table map[string][]string) []string {
	headers := make([]string, 0, len(table))
	for header := range table {
		headers = append(headers, header)
	}
	sort.Strings(headers)
	return headers
}

// tableRows renders the column-keyed table as CSV-like rows, following
// the same stable header order.
func tableRows(table map[string][]string) []string {
	headers := sortedHeaders(table)

	rowCount := 0
	for _, column := range table {
		rowCount = len(column)
		break
	}

	rows := make([]string, 0, rowCount)
	for i := 0; i < rowCount; i++ {
		values := make([]string, len(headers))
		for j, header := range headers {
			values[j] = table[header][i]
		}
		rows = append(rows, strings.Join(values, ","))
	}
	return rows
}
