// Package chat provides the user-facing interfaces for asking questions
// about the energy data.
package chat

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"smartenergy/internal/ai"
	"smartenergy/internal/energy"
)

// welcome is printed once when a CLI session starts.
const welcome = `Smart Home Energy Assistant
Ask anything about the loaded energy data (e.g. "How much energy does the TV use in total?").
Type tips for energy-saving recommendations.
Type exit or quit to leave.
`

// RunCLI starts the terminal chat loop. It reads questions from in and
// writes answers to out until the user types exit or quit.
//
// Input and output are injected so the loop can be tested without a
// terminal.
func RunCLI(asker ai.AskClient, recommender ai.TipGenerator, table map[string][]string, in io.Reader, out io.Writer) error {
	fmt.Fprint(out, welcome)

	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "\nYou> ")

		if !scanner.Scan() {
			// End of input (EOF): end the session gracefully.
			fmt.Fprintln(out)
			return scanner.Err()
		}

		// Strip a UTF-8 BOM first: piped or redirected input on Windows
		// can carry one, and it would otherwise break command matching.
		raw := strings.TrimPrefix(scanner.Text(), string(rune(0xFEFF)))
		question := strings.TrimSpace(raw)
		switch question {
		case "":
			// Ignore blank lines without calling the model.
			continue
		case "exit", "quit":
			fmt.Fprintln(out, "Goodbye!")
			return nil
		case "tips", "recommend":
			printTips(recommender, table, out)
			continue
		}

		answer, err := asker.Ask(table, question)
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

// printTips computes the energy statistics and asks the recommender for
// tips, writing the result to out.
func printTips(recommender ai.TipGenerator, table map[string][]string, out io.Writer) {
	stats, err := energy.ComputeStats(table)
	if err != nil {
		fmt.Fprintf(out, "AI error: could not compute statistics: %v\n", err)
		return
	}

	tips, err := recommender.Generate(ai.BuildRecommendationPrompt(stats))
	if err != nil {
		fmt.Fprintf(out, "AI error: %v\n", err)
		return
	}
	if strings.TrimSpace(tips) == "" {
		fmt.Fprintln(out, "AI: I could not come up with tips right now.")
		return
	}

	fmt.Fprintf(out, "AI: %s\n", tips)
}
