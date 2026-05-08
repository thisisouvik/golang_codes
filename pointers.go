package main

import "fmt"

func main7(){

	x, y := 2, 100
	
	p := &x
	fmt.Println(&p)

	*p = 5
	fmt.Println(&p)


	p = &y
	*p = *p/25
	fmt.Println(&p)
}