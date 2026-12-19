// Command smartenergy runs the smart-home energy assistant.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"smartenergy/internal/ai"
	"smartenergy/internal/energy"

	"github.com/joho/godotenv"
)

func main() {
	dataPath := flag.String("data", "data-series.csv", "path to the energy CSV file")
	flag.Parse()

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

	// Load the energy data from disk
	table, err := energy.LoadEnergyCSV(*dataPath)
	if err != nil {
		fmt.Println("Error loading energy data:", err)
		os.Exit(1)
	}

	rows := 0
	for _, column := range table {
		rows = len(column)
		break
	}
	fmt.Printf("Loaded %d data rows, %d columns from %s\n", rows, len(table), *dataPath)

	// Example usage of ConnectAIModel
	client := &http.Client{}
	connector := &ai.AIModelConnector{Client: client}
	payload := ai.Inputs{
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
