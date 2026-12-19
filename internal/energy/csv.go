// Package energy loads and parses smart-home energy CSV data.
package energy

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

// CsvToSlice converts CSV data to a map of slices, where each key is a
// column header and each value is the list of that column's values.
func CsvToSlice(csvData string) (map[string][]string, error) {
	reader := csv.NewReader(strings.NewReader(csvData))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	// Guard against inputs that would otherwise crash or produce a
	// useless empty table.
	if len(records) == 0 {
		return nil, fmt.Errorf("CSV input is empty: no header row found")
	}
	if len(records) == 1 {
		return nil, fmt.Errorf("CSV has a header but no data rows")
	}

	result := make(map[string][]string)
	headers := records[0]

	for _, header := range headers {
		result[header] = []string{}
	}

	for _, row := range records[1:] {
		for i, value := range row {
			result[headers[i]] = append(result[headers[i]], value)
		}
	}

	return result, nil
}

// LoadEnergyCSV reads a CSV file from disk and parses it into a table.
func LoadEnergyCSV(path string) (map[string][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read %q: %w", path, err)
	}

	table, err := CsvToSlice(string(data))
	if err != nil {
		return nil, fmt.Errorf("could not parse %q: %w", path, err)
	}

	return table, nil
}
