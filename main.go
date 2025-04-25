package main

import (
	"fmt"
	"gorepo-cli/pkg/prompt"
)

func main() {
	askStr := prompt.New[int]()
	v, _ := askStr.Ask("what is your name", 0, true)
	fmt.Println("===", v)
}
