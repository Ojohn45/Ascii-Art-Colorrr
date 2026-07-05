package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	var subString string
	var fullString string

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

	args := flag.Args()

	if len(args) == 2 {
		subString = args[0]
		fullString = args[1]

		coloredSubstring := colorCode + subString + reset
		coloredOutput := strings.ReplaceAll(fullString, subString, coloredSubstring)
		fmt.Println(coloredOutput)
	} else {
		subString = ""
		fullString = args[0]

		coloredOutput := colorCode + fullString + reset
		fmt.Println(coloredOutput)
	}

	fmt.Println("Substring:", subString)

}
