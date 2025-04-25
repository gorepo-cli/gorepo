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
			input:        "nohokd",
			expected:     "nohokd",
		},
	}

	originalStdin := os.Stdin

	for _, tt := range testCases {
		t.Run(tt.it, func(t *testing.T) {
			// Create a temporary file to simulate user input
			tempFile, err := os.CreateTemp("", "input")
			if err != nil {
				t.Fatalf("failed to create temp file: %v", err)
			}
			defer os.Remove(tempFile.Name()) // Clean up

			// Write the input to the temporary file
			tempFile.WriteString(tt.input)
			tempFile.Close() // Close the file to flush the writes

			// Open the temporary file for reading
			tempFile, err = os.Open(tempFile.Name())
			if err != nil {
				t.Fatalf("failed to open temp file: %v", err)
			}
			defer tempFile.Close()

			// Redirect stdin to the temporary file
			os.Stdin = tempFile

			prompt := New[string]()
			result, err := prompt.Ask(tt.question, tt.defaultValue, tt.mandatory)

			if err != nil {
				//fmt.Println("=====", err)
			}
			//if (err != nil) != tt.expectError {
			//	t.Errorf("expected error: %v, got: %v", tt.expectError, err)
			//}
			if result != tt.expected {
				t.Errorf("expected: %v, got: %v", tt.expected, result)
			}
		})
	}

	os.Stdin = originalStdin
}
