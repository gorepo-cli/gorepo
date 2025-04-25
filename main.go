package main

import (
	"fmt"
	"gorepo-cli/pkg/prompt"
)

func main() {
	askStr := prompt.New[string]()
	v, _ := askStr.Select("what is your name", []prompt.SelectOption[string]{
		{
			Value:       "nohokd",
			Description: "select nohokd",
		},
		{
			Value:       "john",
			Description: "select john",
		},
	}, false)
	fmt.Println("===", v)
}
