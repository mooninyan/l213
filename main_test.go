package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestParseFields проверяет функцию parseFields на корректность разбора строк с номерами полей.
func TestParseFields(t *testing.T) {
	tests := []struct {
		name      string // Название тестового случая.
		fieldsStr string // Входная строка для парсинга.
		expected  []int  // Ожидаемый результат (слайс целых чисел).
		err       bool   // Ожидается ли ошибка.
	}{
		{"single field", "1", []int{1}, false},
		{"multiple fields", "1,3,5", []int{1, 3, 5}, false},
		{"range", "1-3", []int{1, 2, 3}, false},
		{"mixed", "1,3-5,7", []int{1, 3, 4, 5, 7}, false},
		{"invalid range", "3-1", nil, true},
		{"invalid field num", "0", nil, true},
		{"invalid field num in range", "0-3", nil, true},
		{"non-numeric", "a", nil, true},
		{"empty string", "", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseFields(tt.fieldsStr)
			if (err != nil) != tt.err {
				t.Errorf("parseFields() error = %v, wantErr %v", err, tt.err)
				return
			}
			if !tt.err && !compareIntSlices(result, tt.expected) {
				t.Errorf("parseFields() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// compareIntSlices сравнивает два слайса целых чисел.
func compareIntSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}

// TestRun проверяет основную логику обработки строк функцией run.
func TestRun(t *testing.T) {
	tests := []struct {
		name     string // Название тестового случая.
		config   config // Конфигурация для функции run.
		input    string // Входная строка.
		expected string // Ожидаемый вывод.
	}{
		{
			name:     "default delimiter, single field",
			config:   config{fields: []int{1}, delimiter: "\t", separated: false},
			input:    "field1\tfield2\tfield3\n",
			expected: "field1\n",
		},
		{
			name:     "custom delimiter, multiple fields",
			config:   config{fields: []int{1, 3}, delimiter: ",", separated: false},
			input:    "field1,field2,field3\n",
			expected: "field1,field3\n",
		},
		{
			name:     "range fields",
			config:   config{fields: []int{2, 3}, delimiter: "\t", separated: false},
			input:    "field1\tfield2\tfield3\n",
			expected: "field2\tfield3\n",
		},
		{
			name:     "separated flag, line with delimiter",
			config:   config{fields: []int{1}, delimiter: ",", separated: true},
			input:    "field1,field2\nfieldA\n",
			expected: "field1\n",
		},
		{
			name:     "separated flag, line without delimiter",
			config:   config{fields: []int{1}, delimiter: ",", separated: true},
			input:    "fieldA\n",
			expected: "",
		},
		{
			name:     "field out of bounds",
			config:   config{fields: []int{5}, delimiter: "\t", separated: false},
			input:    "field1\tfield2\n",
			expected: "\n", // Должна быть пустая строка, если поля не найдены
		},
		{
			name:     "no fields specified, separated false",
			config:   config{fields: []int{}, delimiter: "\t", separated: false},
			input:    "field1\tfield2\n",
			expected: "field1\tfield2\n",
		},
		{
			name:     "no fields specified, separated true",
			config:   config{fields: []int{}, delimiter: "\t", separated: true},
			input:    "field1\tfield2\nfieldA\n",
			expected: "field1\tfield2\n",
		},
		{
			name:     "line without delimiter, separated false, fields specified",
			config:   config{fields: []int{1}, delimiter: ",", separated: false},
			input:    "singleline\n",
			expected: "singleline\n",
		},
		{
			name:     "line without delimiter, separated false, fields specified, multiple lines",
			config:   config{fields: []int{1}, delimiter: ",", separated: false},
			input:    "singleline\nfield1,field2\n",
			expected: "singleline\nfield1\n",
		},
		{
			name:     "empty input",
			config:   config{fields: []int{1}, delimiter: "\t", separated: false},
			input:    "",
			expected: "",
		},
		{
			name:     "empty line",
			config:   config{fields: []int{1}, delimiter: "\t", separated: false},
			input:    "\n",
			expected: "\n",
		},
		{
			name:     "empty line with delimiter",
			config:   config{fields: []int{1}, delimiter: ",", separated: false},
			input:    ",\n",
			expected: "\n",
		},
		{
			name:     "empty line with delimiter and separated",
			config:   config{fields: []int{1}, delimiter: ",", separated: true},
			input:    ",\n",
			expected: "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputBuffer := strings.NewReader(tt.input)
			outputBuffer := new(bytes.Buffer)
			err := run(tt.config, inputBuffer, outputBuffer)
			if err != nil {
				t.Fatalf("run() error = %v", err)
			}
			if outputBuffer.String() != tt.expected {
				t.Errorf("run() got = %q, want %q", outputBuffer.String(), tt.expected)
			}
		})
	}
}
