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
	nr_of_r := strings.Count(input, "r")
	nr_of_o := strings.Count(input, "o")
	nr_of_y := strings.Count(input, "y")
	nr_of_g := strings.Count(input, "g")
	nr_of_b := strings.Count(input, "b")
	nr_of_v := strings.Count(input, "v")

	new_input := ""
	for i := 0; i < nr_of_r; i++ {
		new_input += "r"
	}

	for i := 0; i < nr_of_v; i++ {
		new_input += "v"
	}

	for i := 0; i < nr_of_b; i++ {
		new_input += "b"
	}

	for i := 0; i < nr_of_g; i++ {
		new_input += "g"
	}

	for i := 0; i < nr_of_y; i++ {
		new_input += "y"
	}

	for i := 0; i < nr_of_o; i++ {
		new_input += "o"
	}

	taken := 0
	current_program := "r"
	next_program := ""

	for char := range strings.SplitSeq(new_input, "") {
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

	fmt.Printf("SOLUTION 2:\n")
	fmt.Println(taken)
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
