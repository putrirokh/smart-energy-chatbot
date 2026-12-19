package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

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
	Client *http.Client
}

// CsvToSlice converts CSV data to a map of slices.
func CsvToSlice(csvData string) (map[string][]string, error) {
	reader := csv.NewReader(strings.NewReader(csvData))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	result := make(map[string][]string)
	headers := records[0]

	for _, header := range headers {
		result[header] = []string{}
	}

	for _, row := range records[1:] {
		for i, value := range row {
			result[headers[i]] = append(result[headers[i]], value)
		}
	}

	return result, nil
}

// ConnectAIModel sends a request to the AI model and returns the response.
func (c *AIModelConnector) ConnectAIModel(payload Inputs, token string) (Response, error) {
	url := "https://api-inference.huggingface.co/models/google/tapas-base-finetuned-wtq"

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

func main() {
	// Load the environment variables from the .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		return
	}

	// Get the Hugging Face token from the environment variable
	token := os.Getenv("HUGGINGFACE_TOKEN")
	if token == "" {
		fmt.Println("HUGGINGFACE_TOKEN is not set in the .env file")
		return
	}

	// Example usage of CsvToSlice
	csvData := `Date,Time,Appliance,Energy_Consumption,Room,Status
2022-01-01,00:00,Refrigerator,1.2,Kitchen,On
2022-01-01,01:00,Refrigerator,1.2,Kitchen,On`
	table, err := CsvToSlice(csvData)
	if err != nil {
		fmt.Println("Error converting CSV to slice:", err)
		return
	}
	fmt.Println("Table:", table)

	// Example usage of ConnectAIModel
	client := &http.Client{}
	connector := &AIModelConnector{Client: client}
	payload := Inputs{
		Table: table,
		Query: "What is the energy consumption of the Refrigerator?",
	}
	response, err := connector.ConnectAIModel(payload, token)
	if err != nil {
		fmt.Println("Error connecting to AI model:", err)
		return
	}
	fmt.Println("Response:", response)
}
