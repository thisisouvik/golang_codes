package main

import (
	"fmt"
	"math/cmplx"
)
const s = "souvik"

var (
	Tobe bool = false
	x int64 = 1 << 63 -1     // 1 * 2^63 -1
	z complex128 = cmplx.Sqrt(-5 + 3i)
)

func runfunctionDemo3() {
	fmt.Printf("Type: %T Value: %v\n", Tobe, Tobe)   //%T for character type 
	fmt.Printf("Type: %T Value: %v\n", x, x)
	fmt.Printf("Type: %T Value: %v\n", z, z)
	fmt.Printf("Type: %T Value: %v\n", s, s)
}
