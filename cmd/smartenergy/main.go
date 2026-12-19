// Command smartenergy runs the smart-home energy assistant.
package main

import (
	"fmt"
	"net/http"
	"os"

	"smartenergy/internal/ai"
	"smartenergy/internal/energy"

	"github.com/joho/godotenv"
)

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
	table, err := energy.CsvToSlice(csvData)
	if err != nil {
		fmt.Println("Error converting CSV to slice:", err)
		return
	}
	fmt.Println("Table:", table)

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
