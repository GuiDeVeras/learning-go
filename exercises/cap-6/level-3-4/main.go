package main

import (
	"fmt"
)

func main () {
	x := 2007;
	for {
		fmt.Printf ("%d ", x);
		x++;
		if x == 2027 {
			break;
		}
	}
	fmt.Println ();
	
	
}
