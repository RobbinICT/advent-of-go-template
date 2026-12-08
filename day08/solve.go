package day08

import "fmt"

func SolvePuzzle1(input string) int {
	seed := "krtmwjgn"
	password := seed
	pass_start := 1268
	pass_length := 16
	step := 1
	index := 0

	for {
		fmt.Println(password)
		addition := string(password[index : index+step])
		fmt.Println(addition)
		password += reverseAddition(addition)
		// fmt.Println(reverseAddition(addition))
		fmt.Println(password)
		fmt.Println("---------")
		if len(password) > pass_start+pass_length+10 {
			//fmt.Println(password)
			fmt.Println("\n\n ANSWER:")
			fmt.Println(password[pass_start-1 : pass_start+pass_length-1])
			panic("DONE")
		}
		step++
		index++
	}

	return 0
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}

func reverseAddition(addition string) string {
	new_string := ""
	for _, v := range addition {
		new_string = string(v) + new_string
	}
	return new_string
}
