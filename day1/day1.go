package day1

import (
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed input.txt
var rawInput string

type keyVal struct {
	key string
	val int
}

func ascendingProduct(rawInput string) {
	var product int
	sliced := strings.Split(rawInput, "\n")
	// create hash map for items
	dict := make(map[string]int, len(sliced))

	for i := range sliced {
		// check if current index is in hash map
		_, ok := dict[sliced[i]]

		if ok {
			dict[sliced[i]]++
		} else {
			dict[sliced[i]] = 1
		}
	}

	//sort map in ascending order
	var sortedDict []keyVal

	for k, v := range dict {
		sortedDict = append(sortedDict, keyVal{k, v})
	}

	sort.Slice(sortedDict, func(i, j int) bool {
		return sortedDict[i].val < sortedDict[j].val
	})

	tallest := []string{sortedDict[len(sortedDict)-1].key, sortedDict[len(sortedDict)-2].key, sortedDict[len(sortedDict)-3].key}

	tallInts := make([]int, 0, len(tallest))

	// multiply tallest[] and return int val
	for t := range tallest {
		num, err := strconv.Atoi(tallest[t])
		if err != nil {
			fmt.Println("wrong")
		} else {
			tallInts = append(tallInts, num)
		}
	}

	product = tallInts[0] * tallInts[1] * tallInts[2]

	fmt.Println(product)
}

func descendingProduct(rawInput string) {
	var product int
	sliced := strings.Split(rawInput, "\n")
	// create hash map for items
	dict := make(map[string]int, len(sliced))

	for i := range sliced {
		// check if current index is in hash map
		_, ok := dict[sliced[i]]

		if ok {
			dict[sliced[i]]++
		} else {
			dict[sliced[i]] = 1
		}
	}

	//sort map in ascending order
	var sortedDict []keyVal

	for k, v := range dict {
		sortedDict = append(sortedDict, keyVal{k, v})
	}

	sort.Slice(sortedDict, func(i, j int) bool {
		return sortedDict[i].val > sortedDict[j].val
	})

	smallest := []string{sortedDict[len(sortedDict)-1].key, sortedDict[len(sortedDict)-2].key, sortedDict[len(sortedDict)-3].key}

	smallInts := make([]int, 0, len(smallest))

	// multiply tallest[] and return int val
	for s := range smallest {
		num, err := strconv.Atoi(smallest[s])
		if err != nil {
			fmt.Println("wrong")
		} else {
			smallInts = append(smallInts, num)
		}
	}

	product = smallInts[0] * smallInts[1] * smallInts[2]
	fmt.Println(smallInts)
	fmt.Println(product)
}
