package main

import (
	"fmt"
)

func main() {
	
	x := 10 == 10
	fmt.Printf("%t\n", x)
	x = 10 <= 5
	fmt.Printf("%t\n", x)
	x = 10 >= 5
	fmt.Printf("%t\n", x)
	x = 10 < 5
	fmt.Printf("%t\n", x)
	x = 10 > 5
	fmt.Printf("%t\n", x)
	
}
