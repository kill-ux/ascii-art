package main

import (
	"fmt"
	"os"

	asciiart "asciiart/func"
)

func main() {
	// arguments not valide
	if len(os.Args) != 2 {
		fmt.Println("Your args is not valid")
		return
	}
	str := os.Args[1]
	asciiart.Art(str)
}
