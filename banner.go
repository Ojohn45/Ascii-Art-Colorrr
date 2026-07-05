package main

import (
	"fmt"
	"os"
	"strings"
)

func loadFont(banner string) map[rune][]string {
	data, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("ERROR:", err)
		return nil
	}

	if len(data) == 0 {
		fmt.Println("Nothing inside banner file")
		return nil
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) != 855 {
		fmt.Println("Incomplete bnner file")
		return nil
	}

	font := make(map[rune][]string)

	for ch := ' '; ch <= '~'; ch++ {
		start := (int(ch) - 32) * 9
		font[ch] = lines[start+1 : start+9]
	}

	if len(font) < 95 {
		fmt.Println("Incomplete ascii charaters")
		return nil
	}

	return font
}
