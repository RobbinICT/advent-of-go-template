package day11

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func SolvePuzzle1(input string) int {
	acc := 2026
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		temp_acc := acc
		line := scanner.Text()
		should_be_updated := true
		if strings.Contains(line, "if") {
			if strings.Contains(line, ">") {
				gt_s_number := strings.Split(line, "> ")[1]
				gt_number, _ := strconv.Atoi(gt_s_number)
				if temp_acc > gt_number {
					fmt.Printf("Corr: %d is greater than %d\n", temp_acc, gt_number)
					should_be_updated = true
				} else {
					fmt.Printf("Fail: %d is NOT greater than %d\n", temp_acc, gt_number)
					should_be_updated = false
				}
			} else if strings.Contains(line, "<") {
				st_s_number := strings.Split(line, "< ")[1]
				st_number, _ := strconv.Atoi(st_s_number)
				if temp_acc < st_number {
					fmt.Printf("Corr: %d is smaller than %d\n", temp_acc, st_number)
					should_be_updated = true
				} else {
					fmt.Printf("Fail: %d is NOT smaller than %d\n", temp_acc, st_number)
					should_be_updated = false
				}
			}
		}

		if strings.Contains(line, "acc = acc + ") {
			// acc + number
			s_number := line[12:]
			s2_number := strings.Split(s_number, " ")[0]
			number, _ := strconv.Atoi(s2_number)
			fmt.Printf("+ Found %d in string\n", number)
			temp_acc = acc + number
			fmt.Printf("+ Will it be: %d\n", temp_acc)
		} else {
			// number - acc
			s_number := line[6:]
			s2_number := strings.Split(s_number, " ")[0]
			number, _ := strconv.Atoi(s2_number)
			fmt.Printf("- Found %d in string\n", number)
			temp_acc = number - acc
			fmt.Printf("- Will it be: %d?\n", temp_acc)
		}

		if should_be_updated {
			acc = temp_acc
			fmt.Printf("Updated: %d\n\n", acc)
		} else {
			fmt.Printf("NOT Updated: %d\n\n", acc)
		}
	}

	fmt.Printf("Answer: %c", acc)
	return acc
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}
