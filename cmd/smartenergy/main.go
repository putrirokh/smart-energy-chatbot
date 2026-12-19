// Command smartenergy runs the smart-home energy assistant.
package main

import (
	"flag"
	"fmt"
	"os"

	"smartenergy/internal/ai"
	"smartenergy/internal/chat"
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

	// Start the interactive chat session
	asker := ai.NewOllamaClientFromEnv()
	if err := chat.RunCLI(asker, table, os.Stdin, os.Stdout); err != nil {
		fmt.Println("chat session error:", err)
		os.Exit(1)
	}
}
