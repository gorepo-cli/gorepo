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
	Select(question string, choices []SelectOption[T], mandatory bool) (T, error)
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

func (p Prompt[T]) Select(question string, choices []SelectOption[T], mandatory bool) (T, error) {
	formated := formatQuestion(question, "", mandatory)
	fmt.Println(formated)
	for i, c := range choices {
		fmt.Println(colors.Info(fmt.Sprintf("-[%d] ", i+1)) + c.Description)
	}
	if !mandatory {
		fmt.Println(colors.Info(fmt.Sprint("-[s] ")) + "skip")
	}
	var zero T
	for {
		reader := bufio.NewReader(os.Stdin)
		responseStr, err := reader.ReadString('\n')
		if err != nil {
			return zero, err
		}
		responseStr = strings.TrimSpace(responseStr)
		if !mandatory && responseStr == "s" {
			return zero, nil
		}
		converted, err := strconv.Atoi(responseStr)
		if err != nil {
			fmt.Print(colors.Warning("You must enter a valid option "))
			continue
		}
		if converted < 1 || converted > len(choices) {
			fmt.Print(colors.Warning("You must enter a valid option "))
			continue
		}
		return choices[converted-1].Value, nil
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
