package main

import "fmt"

func main10()  {
	var a[2]string
	a[0] = "Hello"
	a[1] = "World"

	fmt.Println(len(a))
	fmt.Println(a[0], a[1])
	fmt.Println(a)

	b := [6]int{1,2,3,4,5,6}
	fmt.Println(b)

	var s[]int = b[1:2]
	fmt.Println(s)
}