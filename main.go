package main

import (
	"fmt"
	"math"
)

func swap(a string, b uint) (uint, string) {
	return b, a
}

func main() {
	res, s := swap("This is from Swap function", 90)

	fmt.Println(res, s, math.Pi)
}
