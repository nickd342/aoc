package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// read the file to be processed
	file, ferr := os.ReadFile("day1-input.txt")
	if ferr != nil {
		log.Fatal(ferr)
	}
	// fmt.Println(string(file))

	// break the file into a slice of stings
	packagenum := strings.Fields(string(file))
	// fmt.Println(packagenum)

	// map the strings to count the occurance of each unique value
	counts := make(map[string]int)
	for _, v := range packagenum {
		counts[v]++
	}
	// fmt.Println(counts)

	// create a struct to hold the package id and number of time it appears
	type kv struct {
		Key   string
		Value int
	}

	// load the values into the ascending slice
	var sortedcountasc []kv
	for k, v := range counts {
		sortedcountasc = append(sortedcountasc, kv{k, v})
	}

	// sort the slice/struct into ascending order by highest number of occurances
	sort.Slice(sortedcountasc, func(i, j int) bool {
		return sortedcountasc[i].Value > sortedcountasc[j].Value
	})
	// fmt.Println(sortedcountasc)

	// convert the value of the first slice position
	firsta, firsterra := strconv.Atoi(sortedcountasc[0].Key)
	if firsterra != nil {
		log.Fatal(firsterra)
	}

	// convert the value of the second slice position
	seconda, seconderra := strconv.Atoi(sortedcountasc[1].Key)
	if seconderra != nil {
		log.Fatal(seconderra)
	}

	// convert the value of the third slice position
	thirda, thirderra := strconv.Atoi(sortedcountasc[2].Key)
	if thirderra != nil {
		log.Fatal(thirderra)
	}

	// calculate the answer to day 1 problem 1
	answerasc := firsta * seconda * thirda

	// load the values into the descending slice
	var sortedcountdesc []kv
	for k, v := range counts {
		sortedcountdesc = append(sortedcountdesc, kv{k, v})
	}

	// sort the slice/struct into descending order by lowest number of occurances
	sort.Slice(sortedcountdesc, func(i, j int) bool {
		return sortedcountdesc[i].Value < sortedcountdesc[j].Value
	})
	// fmt.Println(sortedcountdesc)

	// convert the value of the first slice position
	firstd, firsterrd := strconv.Atoi(sortedcountdesc[0].Key)
	if firsterrd != nil {
		log.Fatal(firsterrd)
	}

	// convert the value of the second slice position
	secondd, seconderrd := strconv.Atoi(sortedcountdesc[1].Key)
	if seconderrd != nil {
		log.Fatal(seconderrd)
	}

	// convert the value of the third slice position
	thirdd, thirderrd := strconv.Atoi(sortedcountdesc[2].Key)
	if thirderrd != nil {
		log.Fatal(thirderrd)
	}

	// calculate the answer to day 1 problem 2
	answerdesc := firstd * secondd * thirdd

	// print the answer to day 1
	fmt.Print("The three most common packages multiply to: ")
	fmt.Println(answerasc)

	// print the answer to day 2
	fmt.Print("The three least common packages multiply to: ")
	fmt.Println(answerdesc)
}
