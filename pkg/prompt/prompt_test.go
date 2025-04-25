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

func TestSelect_String(t *testing.T) {
	var testCases = []struct {
		it        string
		question  string
		choices   []SelectOption[string]
		mandatory bool
		input     string
		expected  string
	}{
		{
			it:       "should return the selected choice",
			question: "select a choice",
			choices: []SelectOption[string]{
				{
					Value:       "choix1",
					Description: "Choix 1",
				},
				{
					Value:       "choix2",
					Description: "Choix 2",
				},
			},
			mandatory: true,
			input:     "2\n",
			expected:  "choix2",
		},
		{
			it:       "should allow to skip when not mandatory",
			question: "select a choice",
			choices: []SelectOption[string]{
				{
					Value:       "choix1",
					Description: "Choix 1",
				},
				{
					Value:       "choix2",
					Description: "Choix 2",
				},
			},
			mandatory: false,
			input:     "s\n",
			expected:  "",
		},
		{
			it:       "should ask again to skip when mandatory",
			question: "select a choice",
			choices: []SelectOption[string]{
				{
					Value:       "choix1",
					Description: "Choix 1",
				},
				{
					Value:       "choix2",
					Description: "Choix 2",
				},
			},
			mandatory: false,
			input:     "s\n",
			expected:  "",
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
			result, _ := prompt.Select(tt.question, tt.choices, tt.mandatory)
			if result != tt.expected {
				t.Errorf("expected: %v, got: %v", tt.expected, result)
			}
		})
	}

	os.Stdin = originalStdin
}
