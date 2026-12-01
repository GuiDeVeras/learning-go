package main

import (
	"fmt"
)

func main () {

	for x := 2; x < 4; x++ {
		if (x % 2 == 0) {
			fmt.Printf("O número %d é par\n", x);
		} else {
			fmt.Printf("O número %d é ímpar\n", x);
		}
	}
	
}
