package main

import "fmt"

func main3()  {
	defer fmt.Println("World")

	fmt.Println("Hello ")
}

func main6() {
	fmt.Println("Counting down")

	for i := 10; i > 0; i--{
		defer fmt.Println(i)
	}
	fmt.Println("Done")
}