package ai

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestConnectAIModel(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected Response
	}{
		{
			name: "sum aggregator",
			body: `{"answer": "SUM", "coordinates": [[0, 0]], "cells": ["10"], "aggregator": "SUM"}`,
			expected: Response{
				Answer:      "SUM",
				Coordinates: [][]int{{0, 0}},
				Cells:       []string{"10"},
				Aggregator:  "SUM",
			},
		},
		{
			name: "avg aggregator",
			body: `{"answer": "AVG", "coordinates": [[0, 1]], "cells": ["5", "15"], "aggregator": "AVG"}`,
			expected: Response{
				Answer:      "AVG",
				Coordinates: [][]int{{0, 1}},
				Cells:       []string{"5", "15"},
				Aggregator:  "AVG",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// httptest server acts as a fake HuggingFace endpoint, so the
			// test needs no network access and no credentials.
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			connector := &AIModelConnector{
				Client:  server.Client(),
				BaseURL: server.URL,
			}

			payload := Inputs{
				Table: map[string][]string{
					"header1": {"value1"},
					"header2": {"value2"},
				},
				Query: "What is the total?",
			}

			got, err := connector.ConnectAIModel(payload, "test-token")
			if err != nil {
				t.Fatalf("ConnectAIModel() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("ConnectAIModel() = %v, expected %v", got, tt.expected)
			}
		})
	}
}
