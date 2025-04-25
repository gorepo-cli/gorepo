package prompt

import (
	"bufio"
	"fmt"
	"gorepo-cli/pkg/colors"
	"os"
	"strconv"
	"strings"
)

type Methods[T string | bool | int] interface {
	Ask(question string, defaultValue T, mandatory bool) (T, error)
	//Select(question string, choices []SelectOption[T]) (T, error)
}

type SelectOption[T any] struct {
	Value       T
	Description string
}

type Prompt[T string | bool | int] struct{}

var _ Methods[string] = Prompt[string]{}

func New[T string | bool | int]() *Prompt[T] {
	return &Prompt[T]{}
}

func (p Prompt[T]) Ask(question string, defaultValue T, mandatory bool) (T, error) {
	formated := formatQuestion(question, defaultValue, mandatory)
	fmt.Print(formated)
	var zero T
	for {
		reader := bufio.NewReader(os.Stdin)
		responseStr, err := reader.ReadString('\n')
		if err != nil {
			return zero, err
		}
		responseStr = strings.TrimSpace(responseStr)
		if responseStr == "" && !mandatory {
			return defaultValue, nil
		}
		if responseStr == "" && mandatory && defaultValue != zero {
			return defaultValue, nil
		}
		if responseStr == "" && mandatory && defaultValue == zero {
			fmt.Print(colors.Warning("You must enter a value: "))
			continue
		}
		switch any(defaultValue).(type) {
		case string:
			return any(responseStr).(T), nil
		case bool:
			if strings.ToLower(responseStr) == "y" || strings.ToLower(responseStr) == "yes" {
				return any(true).(T), nil
			}
			if strings.ToLower(responseStr) == "n" || strings.ToLower(responseStr) == "no" {
				return any(false).(T), nil
			}
			fmt.Println("You must enter y or n ")
			continue
		case int:
			converted, err := strconv.Atoi(responseStr)
			if err != nil {
				fmt.Print(colors.Warning("You must enter a valid integer "))
				continue
			}
			return any(converted).(T), nil
		default:
			return zero, fmt.Errorf("prompt.ask.unexpected")
		}
	}
}

func formatQuestion[T string | bool | int](question string, defaultValue T, mandatory bool) string {
	formated := question
	var zero T
	if mandatory {
		formated += colors.Info("*")
	}
	if _, ok := any(defaultValue).(bool); ok {
		formated += colors.Info(" (y/n)")
	}
	if strValue, ok := any(defaultValue).(string); ok && defaultValue != zero {
		formated += colors.Verbose(fmt.Sprintf(" (default: %s)", strValue))
	}
	if intValue, ok := any(defaultValue).(int); ok {
		formated += colors.Verbose(fmt.Sprintf(" (default: %d)", intValue))
	}
	return formated + " "
}

func (p Prompt[T]) Select(question string, choices []SelectOption[T]) (T, error) {
	var zero T
	return zero, nil
}

//func (p *Prompt[T]) askInternal(question string, choicesStr string, defaultValueStr string, l logger.Methods, parser func(string) (T, error)) (T, error) {
//	questionFormatted := question
//	choicesFormatted := ""
//	if choicesStr != "" {
//		choicesFormatted = logger.InfoColor("(" + choicesStr + ")")
//	}
//	defaultValueFormatted := ""
//	if defaultValueStr != "" {
//		defaultValueFormatted = logger.VerboseColor("default: " + defaultValueStr)
//	}
//	l.DefaultInline(questionFormatted + " " + choicesFormatted + " " + defaultValueFormatted + ": ")
//
//	reader := bufio.NewReader(os.Stdin)
//	responseStr, err := reader.ReadString('\n')
//	if err != nil {
//		var zero T
//		return zero, err
//	}
//
//	responseStr = strings.TrimSpace(responseStr)
//	if responseStr == "" {
//		responseStr = defaultValueStr
//	}
//
//	return parser(responseStr)
//}
//
//// Ask implements the Methods interface
//func (p *Prompt[T]) Ask(question string, choices []T, defaultValue T) (T, error) {
//	// Convert choices to string representation if provided
//	choicesStr := ""
//	if len(choices) > 0 {
//		// Simple string representation of choices
//		choiceStrs := make([]string, len(choices))
//		for i, choice := range choices {
//			choiceStrs[i] = fmt.Sprintf("%v", choice)
//		}
//		choicesStr = strings.Join(choiceStrs, "/")
//	}
//
//	// Convert default value to string
//	defaultValueStr := fmt.Sprintf("%v", defaultValue)
//
//	// Use a parser that converts string back to T
//	// This is a simplified implementation and might need adjustment for complex types
//	parser := func(s string) (T, error) {
//		// For simplicity, we're just returning the default value
//		// In a real implementation, you would parse the string to T
//		return defaultValue, nil
//	}
//
//	return p.askInternal(question, choicesStr, defaultValueStr, p.Logger, parser)
//}
//
//// Helper functions for common types
//func AskBool(p *Prompt[bool], question, choices, defaultValue string) (bool, error) {
//	return p.askInternal(question, choices, defaultValue, p.Logger, parseBool)
//}
//
//func AskString(p *Prompt[string], question, choices, defaultValue string) (string, error) {
//	return p.askInternal(question, choices, defaultValue, p.Logger, parseString)
//}
//
//// SingleSelect implements the Methods interface
//func (p *Prompt[T]) SingleSelect(question string, choices []SingleSelectOption[T]) (T, error) {
//	p.Logger.DefaultLn(question)
//
//	// Display choices
//	for i, choice := range choices {
//		p.Logger.DefaultLn(fmt.Sprintf("%s. %s - %s",
//			logger.InfoColor(strconv.Itoa(i+1)),
//			logger.InfoColor(fmt.Sprintf("%v", choice.Value)),
//			logger.VerboseColor(choice.Description)))
//	}
//
//	// Get user selection
//	var selectedIndex int
//	for selectedIndex < 1 || selectedIndex > len(choices) {
//		// Create a string prompt for selection
//		stringPrompt := &Prompt[string]{Logger: p.Logger}
//		choiceStr, err := AskString(stringPrompt, "choice", "1-"+strconv.Itoa(len(choices)), "")
//		if err != nil {
//			var zero T
//			return zero, err
//		}
//
//		selectedIndex, err = strconv.Atoi(choiceStr)
//		if err != nil {
//			var zero T
//			return zero, err
//		}
//	}
//
//	// Return the selected value
//	return choices[selectedIndex-1].Value, nil
//}
