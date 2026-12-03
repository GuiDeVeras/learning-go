package main

import (
	"fmt"
)

func main() {


	var s = make([]int, 10)
	
	for i := 0; i < 10; i++ {
		s[i] = i;
	}
	
	for _, v := range s {
		fmt.Printf ("%d ", v);
	}
	fmt.Printf ("\n%T\n", s);

}
