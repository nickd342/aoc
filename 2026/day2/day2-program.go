package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	// read the file to be processed
	file, ferr := os.ReadFile("day2-input.txt")
	if ferr != nil {
		log.Fatal(ferr)
	}
	//fmt.Println(string(file))

	// break the file into a slice of stings
	program := strings.TrimSpace(string(file))
	//fmt.Println(program)

	// map the key value pairs
	pathkey := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}

	// initialize the path variable
	var path []int

	// loop through each letter and convert it to a number, then store it as the path
	for _, num := range program {
		num := pathkey[string(num)]
		path = append(path, num)
	}

	order := map[int]int{1: 0, 6: 1, 5: 2, 4: 3, 3: 4, 2: 5}

	slices.SortFunc(path, func(a, b int) int {
		return order[a] - order[b]
	})

	// print line path
	fmt.Println(path)

	start_position := 1
	distancetotal := 0
	distance := 0

	for i := 0; i < len(path); i++ {
		next_position := path[i]
		if start_position < next_position {
			distancetotal += next_position - start_position
			distance = next_position - start_position
		}
		if start_position >= next_position {
			distancetotal += 6 - (start_position - next_position)
			distance = 6 - (start_position - next_position)

		}
		start_position = (distance + start_position) % 6
	}
	print("The distance traveled by the robot is:")
	fmt.Println(distancetotal)
}
