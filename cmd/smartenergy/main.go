// Command smartenergy runs the smart-home energy assistant.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"smartenergy/internal/ai"
	"smartenergy/internal/chat"
	"smartenergy/internal/energy"

	"github.com/joho/godotenv"
)

func main() {
	dataPath := flag.String("data", "data-series.csv", "path to the energy CSV file")
	webMode := flag.Bool("web", false, "serve the web chat UI instead of the terminal")
	addr := flag.String("addr", ":8080", "address to listen on in -web mode")
	flag.Parse()

	// Load .env when present. Every setting has a default, so a missing
	// file is fine — this also keeps the Docker image self-contained.
	if err := godotenv.Load(); err != nil {
		if os.IsNotExist(err) {
			fmt.Println("note: no .env file - using default configuration")
		} else {
			fmt.Println("note: could not load .env:", err)
		}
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

	asker := ai.NewOllamaClientFromEnv()

	if *webMode {
		srv := chat.NewServer(asker, asker, table)
		fmt.Printf("Web chat listening on http://localhost%s\n", *addr)
		if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
			fmt.Println("server error:", err)
			os.Exit(1)
		}
		return
	}

	// Interactive chat session in the terminal
	if err := chat.RunCLI(asker, asker, table, os.Stdin, os.Stdout); err != nil {
		fmt.Println("chat session error:", err)
		os.Exit(1)
	}
}
