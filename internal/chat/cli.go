// Package chat provides the user-facing interfaces for asking questions
// about the energy data.
package chat

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"smartenergy/internal/ai"
)

// welcome is printed once when a CLI session starts.
const welcome = `Smart Home Energy Assistant
Ask anything about the loaded energy data (e.g. "How much energy does the TV use in total?").
Type exit or quit to leave.
`

// RunCLI starts the terminal chat loop. It reads questions from in and
// writes answers to out until the user types exit or quit.
//
// Input and output are injected so the loop can be tested without a
// terminal.
func RunCLI(client ai.AskClient, table map[string][]string, in io.Reader, out io.Writer) error {
	fmt.Fprint(out, welcome)

	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "\nYou> ")

		if !scanner.Scan() {
			// End of input (EOF): end the session gracefully.
			fmt.Fprintln(out)
			return scanner.Err()
		}

		question := strings.TrimSpace(scanner.Text())
		switch question {
		case "":
			// Ignore blank lines without calling the model.
			continue
		case "exit", "quit":
			fmt.Fprintln(out, "Goodbye!")
			return nil
		}

		answer, err := client.Ask(table, question)
		if err != nil {
			fmt.Fprintf(out, "AI error: %v\n", err)
			continue
		}
		if strings.TrimSpace(answer) == "" {
			fmt.Fprintln(out, "AI: I could not find that in the data.")
			continue
		}

		fmt.Fprintf(out, "AI: %s\n", answer)
	}
}
