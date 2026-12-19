package energy

import (
	"reflect"
	"testing"
)

func TestCsvToSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string][]string
		wantErr  bool
	}{
		{
			name:  "two columns, one row",
			input: "header1,header2\nvalue1,value2",
			expected: map[string][]string{
				"header1": {"value1"},
				"header2": {"value2"},
			},
		},
		{
			name:  "different headers, one row",
			input: "header3,header4\nvalue3,value4",
			expected: map[string][]string{
				"header3": {"value3"},
				"header4": {"value4"},
			},
		},
		{
			name:    "empty input returns error, not panic",
			input:   "",
			wantErr: true,
		},
		{
			name:    "header only returns error",
			input:   "header1,header2",
			wantErr: true,
		},
		{
			name:    "ragged row returns error",
			input:   "header1,header2\nvalue1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CsvToSlice(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CsvToSlice() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if got != nil {
					t.Errorf("CsvToSlice() = %v with error, expected nil result", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("CsvToSlice() = %v, expected %v", got, tt.expected)
			}
		})
	}
}
