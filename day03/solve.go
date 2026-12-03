package day03

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func SolvePuzzle1(input string) int {
	current_line := 0
	current_x := 0

	current_square_check_away := 1

	max_x_position := 140
	max_y_position := 141

	number_of_squares := 0

	tree := fmt.Sprintf("%c", '#')

	for {
		line := getLineByLineNumber(current_line, input)
		fmt.Printf("Checking line: %d\n", current_line)
		for {
			top_left := getXPostionInLine(current_x, line)
			if top_left == tree {
				fmt.Printf("Found a top_left # (%d, %d)\n", current_x, current_line)
				current_square_check_away = 1
				for {
					top_right := getXPostionInLine(current_x+current_square_check_away, line)
					if top_right == tree {
						fmt.Printf("Found a top_right # (%d, %d)\n", current_x+current_square_check_away, current_line)
						bottom_left_line := getLineByLineNumber(current_line+current_square_check_away, input)
						bottom_left := getXPostionInLine(current_x, bottom_left_line)
						if bottom_left == tree {
							bottom_right := getXPostionInLine(current_x+current_square_check_away, bottom_left_line)
							if bottom_right == tree {
								number_of_squares++
								fmt.Printf("FOUND A SQUARE (%d)", number_of_squares)
							}
						}
					}
					if current_line+current_square_check_away >= max_x_position {
						break
					}
					current_square_check_away++
				}
			}
			if current_x == max_x_position {
				current_x = 0
				break
			}
			current_x++
		}
		if current_line == max_y_position {
			fmt.Printf("\nI have found %d number of squares\n", number_of_squares)
			return 0
		}
		current_line++
	}

	// Get current position

	// Go N to the right and N down

	// If both are tree, go rigth AND down N for bottom right

	// If also tree: SQUARE!

	fmt.Printf("SQUARES FOUND: %d", number_of_squares)
	return 0
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}

func getLineByLineNumber(line_number int, input string) string {
	current_line := 0
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		if current_line == line_number {
			return scanner.Text()
		}
		current_line++
	}

	if line_number >= 141 {
		return ""
	}

	fmt.Printf("THIS SHOULD NOT HAPPEN, GOT LINE %d\n", line_number)
	os.Exit(3)
	return ""
}

func getXPostionInLine(char_number int, line string) string {
	current_char := 0

	for char := range strings.SplitSeq(line, "") {
		if current_char == char_number {
			return char
		}
		if current_char >= 141 {
			return char
		}
		current_char++
	}

	//fmt.Printf("THIS SHOULD NOT HAPPEN, GOT CHAR %d\n", char_number)
	//os.Exit(3)
	return ""
}
