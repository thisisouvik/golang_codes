package main

import "fmt"

func main2() {
	sum := 0
	for i := 0; i < 100; i++ {
		sum = sum + 1
	}
	fmt.Println(sum)
}
