package main

import (
	"flag"
	"fmt"
)

func main() {
	colorFlag := flag.String("color", "", "the color to use")
	flag.Parse()

	args := flag.Args()

	fmt.Println("Color:", *colorFlag)
	fmt.Println("Number of args:", len(args))
	fmt.Println("Args:", args)
}
