package main

import (
	"fmt"
)

func add(x, y int) int { //meaning x int , y int and return type is int
	return x + y
}

func runFunctionDemo() {
	result := add(5, 3)
	fmt.Println("The sum is:", result)
}
