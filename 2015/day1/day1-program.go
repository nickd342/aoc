package main

import (
	"log"
	"os"
	"strings"
	//"fmt"
)

func main() {
	//read the file to work with, store it and any error if it exists
	file, ferr := os.ReadFile("day1-input.txt")
	//check if the error value is not null
	if ferr != nil {
		//print error message and exit
		log.Fatal(ferr)
	}

	// define the variable to store the result floor
	floors := 0

	//print the read file
	//fmt.Println(string(file))

	//define a variable that is the string of the data from the file, but separated by each individual character
	chars := strings.Split(string(file), "")

	// "i" meaning iteration, for each iteration, over the whole range, increment each run of the loop by 1
	for i := 0; i < len(chars); i++ {
		//print the slice character at the current iteration
		//fmt.Println(chars[i])
		//if the character at the iteration is (, increment by 1 and print the current value
		if chars[i] == "(" {
			floors++
			//	fmt.Println(floors)
		}
		//if the character at the iteration is ), decrement by 1 and print the current value
		if chars[i] == ")" {
			floors--
			//	fmt.Println(floors)
		}
	}
	//day 1 part 1 answer
	println("Santa needs to go to floor:")
	println(floors)

	//reset the variable to zero
	floors = 0

	// "i" meaning iteration, for each iteration, over the whole range, increment each run of the loop by 1, break when negative
	for i := 0; i < len(chars); i++ {
		//print the slice character at the current iteration
		//fmt.Println(chars[i])
		//if the character at the iteration is (, increment by 1 and print the current value
		if chars[i] == "(" {
			floors++
			//	fmt.Println(floors)
		}
		//if the character at the iteration is ), decrement by 1 and print the current value
		if chars[i] == ")" {
			floors--
			//	fmt.Println(floors)
		}
		//if the floor number goes negative, store the iteration adding one to fix the start from 0 to 1, print the day 1 part 2 answer
		if floors <= -1 {
			basement := i
			basement++
			println("Santa's in the basement on turn:")
			println(basement)
			break
		}
	}
}
