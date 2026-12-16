package main

import (
	"fmt"
)

func main() {


	var array [5]int;
	for i := 0; i < 5; i++ {
		array[i] = i;
	}
	
	for _, v := range array {
		fmt.Printf ("%d ", v);
	}
	
	fmt.Printf("\n%T\n", array);

}
