package day01

import (
	"bufio"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func SolvePuzzle1(input string) int {
	fmt.Printf("Puzzle 1")
	// Set numbers in array[array]
	dict := make(map[int]int)

	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := scanner.Text()
		number, _ := strconv.Atoi(line)
		dict[number] = dict[number] + 1
	}

	// Order array[array] ASC
	keys := make([]int, 0, len(dict))
	for key := range dict {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return dict[keys[i]] > dict[keys[j]]
	})

	// Get the first 3 elements
	var id1, id2, id3 int
	itter := 0
	for _, key := range keys {
		fmt.Printf("%d: %d\n", key, dict[key])
		if itter == 0 {
			id1 = key
			fmt.Printf("ID 1 is %d\n", id1)
		} else if itter == 1 {
			id2 = key
			fmt.Printf("ID 2 is %d\n", id2)
		} else if itter == 2 {
			id3 = key
			fmt.Printf("ID 3 is %d\n", id3)
		} else if itter > 2 {
			break
		}
		itter++
	}

	// Multiply and print those 3 elements
	solution := id1 * id2 * id3
	fmt.Printf("The solution is %d", solution)
	// 39288496

	return 0
}

func SolvePuzzle2(input string) int {
	fmt.Printf("Puzzle 2")
	// Set numbers in array[array]
	dict := make(map[int]int)

	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := scanner.Text()
		number, _ := strconv.Atoi(line)
		dict[number] = dict[number] + 1
	}

	// Order array[array] ASC
	keys := make([]int, 0, len(dict))
	for key := range dict {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return dict[keys[i]] < dict[keys[j]] // Just switched this around :)
	})

	// Get the first 3 elements
	var id1, id2, id3 int
	itter := 0
	for _, key := range keys {
		fmt.Printf("%d: %d\n", key, dict[key])
		if itter == 0 {
			id1 = key
			fmt.Printf("ID 1 is %d\n", id1)
		} else if itter == 1 {
			id2 = key
			fmt.Printf("ID 2 is %d\n", id2)
		} else if itter == 2 {
			id3 = key
			fmt.Printf("ID 3 is %d\n", id3)
		} else if itter > 2 {
			break
		}
		itter++
	}

	// Multiply and print those 3 elements
	solution := id1 * id2 * id3
	fmt.Printf("The solution is %d", solution)
	// 102181716

	return 0
}

// https://stackoverflow.com/a/56706305
