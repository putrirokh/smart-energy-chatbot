package energy

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Stats summarizes the energy table with the numbers that matter for
// recommendations.
type Stats struct {
	TotalKWh     float64
	PerAppliance map[string]float64
	TopAppliance string
}

// ComputeStats aggregates the table: total consumption, consumption per
// appliance, and the appliance with the highest total.
func ComputeStats(table map[string][]string) (Stats, error) {
	appliances, ok := table["Appliance"]
	if !ok {
		return Stats{}, fmt.Errorf("table has no Appliance column")
	}
	consumption, ok := table["Energy_Consumption"]
	if !ok {
		return Stats{}, fmt.Errorf("table has no Energy_Consumption column")
	}

	perAppliance := make(map[string]float64)
	total := 0.0
	for i, value := range consumption {
		if i >= len(appliances) {
			return Stats{}, fmt.Errorf("row %d has an Energy_Consumption but no Appliance", i+1)
		}
		kwh, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return Stats{}, fmt.Errorf("row %d: %q is not a number", i+1, value)
		}
		perAppliance[appliances[i]] += kwh
		total += kwh
	}

	top := ""
	for _, name := range sortedNames(perAppliance) {
		if top == "" || perAppliance[name] > perAppliance[top] {
			top = name
		}
	}

	return Stats{
		TotalKWh:     total,
		PerAppliance: perAppliance,
		TopAppliance: top,
	}, nil
}

// ApplianceNames returns the appliance names in a stable order.
func (s Stats) ApplianceNames() []string {
	return sortedNames(s.PerAppliance)
}

func sortedNames(perAppliance map[string]float64) []string {
	names := make([]string, 0, len(perAppliance))
	for name := range perAppliance {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
