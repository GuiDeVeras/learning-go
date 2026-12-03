package main

import (
	"fmt"
)

func main() {


	var array [5]int;
	for i := 0; i < 5; i++ {
		array[i] = i;
	}
	
	fmt.Println(array);

}
