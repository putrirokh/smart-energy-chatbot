package ai

import (
	"strings"
	"testing"

	"smartenergy/internal/energy"
)

func TestBuildRecommendationPrompt(t *testing.T) {
	stats := energy.Stats{
		TotalKWh:     2.8,
		PerAppliance: map[string]float64{"TV": 1.6, "Fridge": 1.2},
		TopAppliance: "TV",
	}

	prompt := BuildRecommendationPrompt(stats)

	for _, want := range []string{
		"Total consumption: 2.80 kWh",
		"Fridge 1.20 kWh",
		"TV 1.60 kWh",
		"Highest consumer: TV",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

// fakeGenerator records prompts and returns a canned tip.
type fakeGenerator struct {
	prompts []string
	tip     string
	err     error
}

func (f *fakeGenerator) Generate(prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	return f.tip, f.err
}

// Compile-time check that the fake satisfies the interface.
var _ TipGenerator = (*fakeGenerator)(nil)

func TestRecommend(t *testing.T) {
	gen := &fakeGenerator{tip: "Unplug the TV at night."}
	rec := NewRecommender(gen)

	stats := energy.Stats{
		TotalKWh:     2.8,
		PerAppliance: map[string]float64{"TV": 1.6},
		TopAppliance: "TV",
	}

	tip, err := rec.Recommend(stats)
	if err != nil {
		t.Fatalf("Recommend() error = %v", err)
	}
	if tip != "Unplug the TV at night." {
		t.Errorf("tip = %q", tip)
	}
	if len(gen.prompts) != 1 || !strings.Contains(gen.prompts[0], "Total consumption: 2.80 kWh") {
		t.Errorf("prompt = %q", gen.prompts)
	}
}
