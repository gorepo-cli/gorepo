package prompt

import (
	"os"
	"testing"
)

func TestAsk_String(t *testing.T) {
	var testCases = []struct {
		it           string
		question     string
		defaultValue string
		mandatory    bool
		input        string
		expected     string
	}{
		{
			it:           "should return user's input",
			question:     "what is your name",
			defaultValue: "",
			mandatory:    true,
			input:        "nohokd\n",
			expected:     "nohokd",
		},
		{
			it:           "should return default value",
			question:     "what is your name",
			defaultValue: "defaultName",
			mandatory:    true,
			input:        "\n",
			expected:     "defaultName",
		},
		{
			it:           "should ask again",
			question:     "what is your name",
			defaultValue: "",
			mandatory:    true,
			input:        "\n",
			expected:     "",
		},
	}

	originalStdin := os.Stdin

	for _, tt := range testCases {
		t.Run(tt.it, func(t *testing.T) {
			tempFile, err := os.CreateTemp("", "input")
			if err != nil {
				t.Fatalf("failed to create temp file: %v", err)
			}
			defer os.Remove(tempFile.Name())
			tempFile.WriteString(tt.input)
			tempFile.Close()
			tempFile, err = os.Open(tempFile.Name())
			if err != nil {
				t.Fatalf("failed to open temp file: %v", err)
			}
			defer tempFile.Close()
			os.Stdin = tempFile
			prompt := New[string]()
			result, _ := prompt.Ask(tt.question, tt.defaultValue, tt.mandatory)
			if result != tt.expected {
				t.Errorf("expected: %v, got: %v", tt.expected, result)
			}
		})
	}

	os.Stdin = originalStdin
}
