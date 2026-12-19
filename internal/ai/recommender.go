package ai

import (
	"fmt"
	"strings"

	"smartenergy/internal/energy"
)

// TipGenerator produces text from a plain prompt.
type TipGenerator interface {
	Generate(prompt string) (string, error)
}

// Recommender produces energy-saving tips, grounded in statistics that
// are computed from the data before the model is involved, so the model
// reasons over real numbers instead of guessing.
type Recommender struct {
	generator TipGenerator
}

// NewRecommender wraps a TipGenerator.
func NewRecommender(generator TipGenerator) *Recommender {
	return &Recommender{generator: generator}
}

// Recommend asks the generator for tips based on the given stats.
func (r *Recommender) Recommend(stats energy.Stats) (string, error) {
	return r.generator.Generate(BuildRecommendationPrompt(stats))
}

// BuildRecommendationPrompt renders the computed stats into a prompt
// asking for practical, data-grounded energy-saving advice.
func BuildRecommendationPrompt(stats energy.Stats) string {
	var sb strings.Builder
	sb.WriteString("You are an energy-saving assistant for a smart home.\n")
	sb.WriteString("Here are the measured statistics from the home's energy data:\n")
	sb.WriteString(fmt.Sprintf("- Total consumption: %.2f kWh\n", stats.TotalKWh))

	sb.WriteString("- Per appliance: ")
	names := stats.ApplianceNames()
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = fmt.Sprintf("%s %.2f kWh", name, stats.PerAppliance[name])
	}
	sb.WriteString(strings.Join(parts, ", "))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("- Highest consumer: %s\n", stats.TopAppliance))

	sb.WriteString("\nWrite 3-5 short, practical tips to reduce energy consumption.\n")
	sb.WriteString("Base every tip on the numbers above and mention the appliance by name.\n")

	return sb.String()
}
