package day03

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var max_x_position = 141
var max_y_position = 141

func SolvePuzzle1(input string) int {
	current_line := 0
	current_x := 0

	current_square_check_away := 1

	number_of_squares := 0

	tree := fmt.Sprintf("%c", '#')

	for {
		line := getLineByLineNumber(current_line, input)
		//fmt.Printf("Checking line: %d\n", current_line)
		for {
			top_left := getXPostionInLine(current_x, line)
			if top_left == tree {
				//fmt.Printf("Found a top_left # (%d, %d)\n", current_x, current_line)
				current_square_check_away = 1
				for {
					top_right := getXPostionInLine(current_x+current_square_check_away, line)
					if top_right == tree {
						//fmt.Printf("Found a top_right # (%d, %d)\n", current_x+current_square_check_away, current_line)
						bottom_left_line := getLineByLineNumber(current_line+current_square_check_away, input)
						bottom_left := getXPostionInLine(current_x, bottom_left_line)
						if bottom_left == tree {
							bottom_right := getXPostionInLine(current_x+current_square_check_away, bottom_left_line)
							if bottom_right == tree {
								number_of_squares++
								//fmt.Printf("FOUND A SQUARE (%d)", number_of_squares)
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
			fmt.Printf("\nI have found %d number of squares\n", number_of_squares) // 382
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
	current_y := 0 // line
	current_x := 0 // char

	number_of_squares := 0

	tree := fmt.Sprintf("%c", '#')

	for {
		top_left_line := getLineByLineNumber(current_y, input)
		//fmt.Printf("Checking line: %d\n", current_y)
		for {
			top_left := getXPostionInLine(current_x, top_left_line)
			if top_left == tree {
				fmt.Printf("Found a top_left # (%d, %d)\n", current_x, current_y)
				current_square_check_away_x := 1 // right
				current_square_check_away_y := 0 // down

				for {
					top_right_y := current_y + current_square_check_away_y
					top_right_x := current_x + current_square_check_away_x
					top_right_line := getLineByLineNumber(top_right_y, input)
					top_right := getXPostionInLine(top_right_x, top_right_line)
					if top_right == tree {
						fmt.Printf("Found a top_right # (%d, %d)\n", top_right_x, top_right_y)

						// Check bottom left
						bottom_left_y := current_y + current_square_check_away_x
						bottom_left_x := current_x - current_square_check_away_y
						bottom_left_line := getLineByLineNumber(bottom_left_y, input)
						bottom_left := getXPostionInLine(bottom_left_x, bottom_left_line)

						if bottom_left == tree {
							fmt.Printf("Found a bottom_left # (%d, %d)\n", bottom_left_x, bottom_left_y)

							// Check bottom right
							bottom_right_y := bottom_left_y + current_square_check_away_y
							bottom_right_x := bottom_left_x + current_square_check_away_x
							fmt.Printf("Checking for bottom right at: (%d, %d)\n", bottom_right_x, bottom_right_y)
							bottom_right_line := getLineByLineNumber(bottom_right_y, input)
							bottom_right := getXPostionInLine(bottom_right_x, bottom_right_line)

							if bottom_right == tree {
								number_of_squares++
								fmt.Println("Got a square:")
								fmt.Println(current_x, current_y)
								fmt.Println(top_right_x, top_right_y)
								fmt.Println(bottom_left_x, bottom_left_y)
								fmt.Println(bottom_right_x, bottom_right_y)
							}
						}
					}

					if current_x+current_square_check_away_x >= max_x_position {
						if current_y+current_square_check_away_y >= max_y_position {
							current_square_check_away_x = 1
							current_square_check_away_y = 0
							break
						}
						current_square_check_away_y++
						current_square_check_away_x = 1
					} else {
						current_square_check_away_x++
					}
				}
			}
			if current_x == max_x_position {
				current_x = 0
				break
			}
			current_x++
		}
		if current_y == max_y_position {
			fmt.Printf("\nPUZZLE 2: I have found %d number of squares\n", number_of_squares)
			return number_of_squares
		}
		current_y++
	}

	// 	// Get a tree: top left (TL)

	// 	// Check all plots that are to the right and down from TL
	// 	// a tree is top right TR (ie 4 down, 2 right)

	// 	// For BL: 2 down, 4 right
	// 	// from that tree (BL) then check the same distance from TL to TR
	// 	// a tree is BR, so a square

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

	if line_number >= max_y_position {
		return ""
	}

	if line_number <= 0 {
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
		if current_char >= max_x_position {
			return char
		}
		current_char++
	}

	//fmt.Printf("THIS SHOULD NOT HAPPEN, GOT CHAR %d\n", char_number)
	//os.Exit(3)
	return ""
}
