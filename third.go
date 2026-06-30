package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {

	trials := 1_000_000
	var n int
	fmt.Printf("Enter n :")
	fmt.Scan(&n)
	success := 0
	for range trials {
		a := genBdayList(n)
		b := genUniqueList(a)
		if len(b) < n {
			success++
		}
	}
	fmt.Printf("Birthday clash probability for %d people is %.8f", n, float64(success)/float64(trials)*100)

}

func genUniqueList(s []int) []int {
	keys := make(map[int]struct{})
	list := []int{}

	for _, entry := range s {
		if _, ok := keys[entry]; !ok {
			keys[entry] = struct{}{}
			list = append(list, entry)
		}
	}
	return list
}

func genBdayList(n int) []int {
	bdays := make([]int, n)
	for i := range n {
		bdays[i] = rand.IntN(365)
	}
	return bdays
}
