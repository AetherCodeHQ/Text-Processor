package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: text-processor <file> [wc|upper|lower|stats]")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	mode := "stats"
	if len(os.Args) > 2 {
		mode = os.Args[2]
	}
	s := string(data)
	switch mode {
	case "wc":
		fmt.Printf("words=%d lines=%d chars=%d\n", len(strings.Fields(s)), len(strings.Split(s, "\n")), len(s))
	case "upper":
		fmt.Println(strings.ToUpper(s))
	case "lower":
		fmt.Println(strings.ToLower(s))
	case "stats":
		words := strings.Fields(s)
		letters, digits, punct := 0, 0, 0
		for _, r := range s {
			switch {
			case unicode.IsLetter(r):
				letters++
			case unicode.IsDigit(r):
				digits++
			case unicode.IsPunct(r):
				punct++
			}
		}
		fmt.Printf("words=%d letters=%d digits=%d punct=%d\n", len(words), letters, digits, punct)
	default:
		fmt.Println("unknown mode:", mode)
		os.Exit(1)
	}
}
