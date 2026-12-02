package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	//read the file to work with, store it and any error if it exists
	file, ferr := os.ReadFile("day2-input.txt")
	//check if the error value is not null
	if ferr != nil {
		//print error message and exit
		log.Fatal(ferr)
	}

	// fmt.Println(string(file))
	// split the file into a slice by line breaks
	presents := strings.Split(string(file), "\n")
	// fmt.Println(chars)

	//initialize a slice to store the individual present surface areas
	present_wraps := []int{}
	//initialize a variable to store the collective sum of wrapping paper needed
	present_wraps_sum := 0

	//initialize a slice to store the individual present ribbon length
	present_ribbon := []int{}
	//initialize a variable to store the collective sum of ribbon needed
	present_ribbon_sum := 0

	//for each specific present, break the length, width and height into a slice
	for i := 0; i < len(presents); i++ {
		lwh := strings.Split(string(presents[i]), "x")
		//fmt.Println(lwh)
		//convert the l,w,h into ints
		l, lerr := strconv.Atoi(lwh[0])
		if lerr != nil {
			//print error message and exit
			log.Fatal(lerr)
		}
		w, werr := strconv.Atoi(lwh[1])
		if werr != nil {
			//print error message and exit
			log.Fatal(werr)
		}
		h, herr := strconv.Atoi(lwh[2])
		if herr != nil {
			//print error message and exit
			log.Fatal(herr)
		}

		//fmt.Println(l)
		//fmt.Println(w)
		//fmt.Println(h)

		//find the smallest sides surface area to be added as slack
		small_side := min(l*w, w*h, l*h)
		//fmt.Println(small_side)

		//calculate the surface area of the present
		present_sa := 2*l*w + 2*w*h + 2*l*h
		//fmt.Println(present_sa)

		//combine for a total surface area of wrapping needed
		present_wrap_single := small_side + present_sa

		//append the total to the running total slice
		present_wraps = append(present_wraps, present_wrap_single)

		//calculate the smallest perimeter
		smallest_perim := min((2*l)+(2*w), (2*w)+(2*h), (2*l)+(2*h))
		//calculate the ribbon needed for the bow
		bow_ribbon := (l * w * h)

		//calculate the total ribbon for a single present
		present_ribbon_single := smallest_perim + bow_ribbon

		//append the total to the running total slice
		present_ribbon = append(present_ribbon, present_ribbon_single)
	}

	//calculate the sum of the slice elements for presents
	for _, num := range present_wraps {
		present_wraps_sum += num
	}

	//calculate the sum of the slice elements for ribbons
	for _, num := range present_ribbon {
		present_ribbon_sum += num
	}

	//print the answer to day2 part 1
	fmt.Println("The elves need the following amount of wrapping:")
	fmt.Println(present_wraps_sum)

	//print the answer to day2 part 2
	fmt.Println("The elves need the following amount of ribbon:")
	fmt.Println(present_ribbon_sum)

}
