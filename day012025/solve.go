package day01

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func SolvePuzzle1(input string) int {
	answer := 0
	position := 50
	fmt.Printf("The dial starts at %d\n", position)

	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := scanner.Text()
		side := line[0]
		rotation_value, _ := strconv.Atoi(line[1:])

		if side == 'L' {
			new_position := position - rotation_value
			//fmt.Printf("Position %d - %d = %d\n", position, rotation_value, new_position)
			position = new_position
		} else {
			new_position := position + rotation_value
			//fmt.Printf("Position %d - %d = %d\n", position, rotation_value, new_position)
			position = new_position
		}

		for position >= 100 {
			position -= 100
		}
		for position < 0 {
			position += 100
		}

		if position == 0 {
			answer++
		}

		//fmt.Printf("The dial is rotated %s to point at %d\n\n", line, position)
	}

	fmt.Printf("\nAnswer part 1 is %d\n", answer)

	return 0
}

func SolvePuzzle2(input string) int {
	answer := 0
	position := 50
	fmt.Printf("The dial starts at %d\n", position)

	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := scanner.Text()
		side := line[0]
		rotation_value, _ := strconv.Atoi(line[1:])
		if side == 'L' {
			new_position := position - rotation_value
			//fmt.Printf("Position %d - %d = %d\n", position, rotation_value, new_position)
			position = new_position
		} else {
			new_position := position + rotation_value
			//fmt.Printf("Position %d - %d = %d\n", position, rotation_value, new_position)
			position = new_position
		}

		for position >= 100 {
			position -= 100
			answer++
		}
		for position < 0 {
			position += 100
			answer++
		}

		//fmt.Printf("The dial is rotated %s to point at %d\n\n", line, position)
	}

	fmt.Printf("\nAnswer part 2 is %d\n", answer)
	return 0
}
