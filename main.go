package main

import (
	"flag"
	"fmt"
	"strings"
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
	colorCode := color[*colorFlag]

	if *colorFlag != "" && colorCode == "" {
		fmt.Println("--- Unknown color:", *colorFlag, "---")
		fmt.Println("--- Available colors: red, green, yellow, blue, magenta, cyan, white ---")
		return
	}

	args := flag.Args()

	var subString string
	var fullString string

	banner := "standard.txt"

	switch len(args) {
	case 1:
		fullString = args[0]
	case 2:
		if strings.HasSuffix(args[1], ".txt") {
			fullString = args[0]
			banner = args[1]
		} else {
			subString = args[0]
			fullString = args[1]
		}
	case 3:
		subString = args[0]
		fullString = args[1]
		banner = args[2]
	default:
		fmt.Println("--- Invalid command ---\n--- Usage: go run . [--color=color] [substring] [string] [banner] ---\n\t-- ONLY --")
		return
	}

	if fullString == "\\n" {
		fmt.Println()
		return
	}

	font := loadFont(banner)
	if font == nil {
		return
	}

	output := renderArt(fullString, font, subString, colorCode)
	fmt.Println(output)
}
