package main

import (
	"fmt"
	"time"
)

func main4()  {
	fmt.Print("When Saturday ? ")
	today := time.Now().Weekday()
	switch time.Saturday {
	case today + 0:
		fmt.Println("Today!")
	
	case today + 1:
		fmt.Println("Next day")

	case today + 2:
		fmt.Println("2 days to come")
	
	default :
		fmt.Println("Too Far away...")
	}
}