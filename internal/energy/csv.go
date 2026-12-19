// Package energy loads and parses smart-home energy CSV data.
package energy

import (
	"encoding/csv"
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
