package main

import "fmt"

type Vertex2 struct {
	X int
	Y int
}

func main9()  {
	x := Vertex2{1,2}
	p := &x
	p.X = 87

	fmt.Println(x)

}