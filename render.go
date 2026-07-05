package main

import "strings"

func renderArt(input string, font map[rune][]string, subString string, colorCode string) string {
	reset := "\033[0m"
	inputfile := strings.ReplaceAll(input, "\\n", "\n")
	word := strings.Split(inputfile, "\n")

	var result strings.Builder
	for i, words := range word {
		if words == "" {
			if i != len(word)-1 {
				result.WriteString("\n")
			}
			continue
		}
		
		colorMe := make([]bool, len(words))
		if subString == "" {
	
		for j := range colorMe {
			colorMe[j] = true
			} 
		} else  {
			for pos := 0; pos+len(subString) <= len(words); pos++ {
				if words[pos:pos+len(subString)] == subString {
					for j := pos; j < pos+len(subString); j++ {
						colorMe[j] = true
					}
				}
			}
		}

		for row := 0; row < 8; row++ {
			for pos, ch := range words {
				print := font[ch][row]

				if colorMe[pos] {
					result.WriteString(colorCode + print + reset)
				} else {
					result.WriteString(print)
				}
		
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}
