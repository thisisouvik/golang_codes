package main

import "fmt"

func main()  {
	sum := 1

	for ; sum < 1000; {  //while - just drop the semicolon
		sum += sum
	}
	fmt.Println(sum)
}