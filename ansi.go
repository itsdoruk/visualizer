package main

import "strconv"

const (
	ansiHome  = "\033[H"
	ansiClear = "\033[2J"
	ansiHide  = "\033[?25l"
	ansiShow  = "\033[?25h"
	ansiReset = "\033[0m"
)

func fg(n int) string  { return "\033[38;5;" + strconv.Itoa(n) + "m" }
func bg(n int) string  { return "\033[48;5;" + strconv.Itoa(n) + "m" }
func bold() string     { return "\033[1m" }
func dim() string      { return "\033[2m" }
