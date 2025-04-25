package colors

import "github.com/fatih/color"

var (
	Fatal   = color.New(color.FgRed).SprintFunc()
	Warning = color.New(color.FgHiMagenta).SprintFunc()
	Success = color.New(color.FgGreen).SprintFunc()
	Verbose = color.New(color.FgHiBlack).SprintFunc()
	Info    = color.New(color.FgCyan).SprintFunc()
)
