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
	file, ferr := os.ReadFile("day1-input.txt")
	if ferr != nil {
		log.Fatal(ferr)
	}
	// fmt.Println(string(file))

	packagenum := strings.Fields(string(file))
	// fmt.Println(packagenum)

	counts := make(map[string]int)
	for _, v := range packagenum {
		counts[v]++
	}
	// fmt.Println(counts)

	type kv struct {
		Key   string
		Value int
	}

	var sortedcountasc []kv
	for k, v := range counts {
		sortedcountasc = append(sortedcountasc, kv{k, v})
	}

	sort.Slice(sortedcountasc, func(i, j int) bool {
		return sortedcountasc[i].Value > sortedcountasc[j].Value
	})
	// fmt.Println(sortedcountasc)

	firsta, firsterra := strconv.Atoi(sortedcountasc[0].Key)
	if firsterra != nil {
		log.Fatal(firsterra)
	}

	seconda, seconderra := strconv.Atoi(sortedcountasc[1].Key)
	if seconderra != nil {
		log.Fatal(seconderra)
	}

	thirda, thirderra := strconv.Atoi(sortedcountasc[2].Key)
	if thirderra != nil {
		log.Fatal(thirderra)
	}

	answerasc := firsta * seconda * thirda

	var sortedcountdesc []kv
	for k, v := range counts {
		sortedcountdesc = append(sortedcountdesc, kv{k, v})
	}

	sort.Slice(sortedcountdesc, func(i, j int) bool {
		return sortedcountdesc[i].Value < sortedcountdesc[j].Value
	})
	// fmt.Println(sortedcountdesc)

	firstd, firsterrd := strconv.Atoi(sortedcountdesc[0].Key)
	if firsterrd != nil {
		log.Fatal(firsterrd)
	}

	secondd, seconderrd := strconv.Atoi(sortedcountdesc[1].Key)
	if seconderrd != nil {
		log.Fatal(seconderrd)
	}

	thirdd, thirderrd := strconv.Atoi(sortedcountdesc[2].Key)
	if thirderrd != nil {
		log.Fatal(thirderrd)
	}

	answerdesc := firstd * secondd * thirdd

	fmt.Print("The three most common packages multiply to: ")
	fmt.Println(answerasc)

	fmt.Print("The three least common packages multiply to: ")
	fmt.Println(answerdesc)

}
