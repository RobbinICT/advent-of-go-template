package day02

import (
	"fmt"
	"strings"
)

func SolvePuzzle1(input string) int {
	// r, o, y, g, b, v
	// program := "obbvb"
	taken := 0
	current_program := "r"
	next_program := ""

	for char := range strings.SplitSeq(input, "") {
		for {
			next_program = get_next_program(current_program)
			current_program = next_program
			taken++
			if char == next_program {
				fmt.Printf("%s:%d\n", char, taken)
				break
			}
		}
	}

	fmt.Println(taken)
	return 0
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}

func get_next_program(current_program string) string {
	// r, o, y, g, b, v
	switch current_program {
	case "r":
		return "o" //, "y"
	case "o":
		return "y" //, "g"
	case "y":
		return "g" //, "b"
	case "g":
		return "b" //, "v"
	case "b":
		return "v" //, "r"
	case "v":
		return "r" //, "b"
	}

	return ""
}
