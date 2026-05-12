package main

import "fmt"

func main11()  {
	names := [4]string{
		"Swapan",
		"Swapna",
		"Jatak",
		"Jota",
	}

	fmt.Println(names)

	a := names[0:2]
	b := names[2:4]

	fmt.Println(a,b)

	b[0] = "xyz"

	fmt.Println(a,b)
	fmt.Println(names)
}