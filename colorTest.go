package main

import (
	"flag"
	"fmt"
)

func main() {
	colorFlag := flag.String("color", "", "the color to use")
	flag.Parse()

	color := map[string]string{
		"red":     "\033[31m",
		"green":   "\033[32m",
		"yellow":  "\033[33m",
		"blue":    "\033[34m",
		"magenta": "\033[35m",
		"cyan":    "\033[36m",
		"white":   "\033[37m",
	}

	reset := "\033[0m"

	colorCode := color[*colorFlag]

	fmt.Println("Color code:", colorCode)
	fmt.Println("Reset code:", reset)
}
