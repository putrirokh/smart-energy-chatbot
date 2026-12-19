// Package ai connects to table question-answering models served over HTTP.
package ai

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// defaultURL is the HuggingFace inference endpoint for the TAPAS model.
const defaultURL = "https://api-inference.huggingface.co/models/google/tapas-base-finetuned-wtq"

// Inputs represents the payload structure for the AI model.
type Inputs struct {
	Table map[string][]string `json:"table"`
	Query string              `json:"query"`
}

// Response represents the AI model response structure.
type Response struct {
	Answer      string   `json:"answer"`
	Coordinates [][]int  `json:"coordinates"`
	Cells       []string `json:"cells"`
	Aggregator  string   `json:"aggregator"`
}

// AIModelConnector is responsible for connecting to the AI model.
type AIModelConnector struct {
	Client  *http.Client
	BaseURL string // optional override of defaultURL; used by tests
}

// ConnectAIModel sends a request to the AI model and returns the response.
func (c *AIModelConnector) ConnectAIModel(payload Inputs, token string) (Response, error) {
	url := defaultURL
	if c.BaseURL != "" {
		url = c.BaseURL
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return Response{}, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return Response{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.Client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	var aiResponse Response
	if err := json.NewDecoder(resp.Body).Decode(&aiResponse); err != nil {
		return Response{}, err
	}

	return aiResponse, nil
}
