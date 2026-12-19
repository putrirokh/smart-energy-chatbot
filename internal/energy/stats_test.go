package energy

import "testing"

func TestComputeStats(t *testing.T) {
	table := map[string][]string{
		"Appliance":          {"TV", "TV", "Fridge"},
		"Energy_Consumption": {"0.8", "0.8", "1.2"},
		"Room":               {"Living Room", "Living Room", "Kitchen"},
	}

	stats, err := ComputeStats(table)
	if err != nil {
		t.Fatalf("ComputeStats() error = %v", err)
	}
	if stats.TotalKWh != 2.8 {
		t.Errorf("TotalKWh = %v, expected 2.8", stats.TotalKWh)
	}
	if stats.PerAppliance["TV"] != 1.6 {
		t.Errorf("TV = %v, expected 1.6", stats.PerAppliance["TV"])
	}
	if stats.PerAppliance["Fridge"] != 1.2 {
		t.Errorf("Fridge = %v, expected 1.2", stats.PerAppliance["Fridge"])
	}
	if stats.TopAppliance != "TV" {
		t.Errorf("TopAppliance = %q, expected TV", stats.TopAppliance)
	}
}

func TestComputeStatsErrors(t *testing.T) {
	tests := []struct {
		name  string
		table map[string][]string
	}{
		{name: "missing Appliance column", table: map[string][]string{"Energy_Consumption": {"1.0"}}},
		{name: "missing Energy_Consumption column", table: map[string][]string{"Appliance": {"TV"}}},
		{
			name: "value is not a number",
			table: map[string][]string{
				"Appliance":          {"TV"},
				"Energy_Consumption": {"abc"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ComputeStats(tt.table)
			if err == nil {
				t.Errorf("ComputeStats() expected an error, got none")
			}
		})
	}
}
