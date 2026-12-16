package main

import (
	"fmt"
)

func main () {
	
	letra := 'A';
	
	for x := 1; x <= 26; x++ {
		for y:= 0; y < 3; y++ {
			fmt.Printf ("%U\t %c\n", letra, letra);
		}
		fmt.Println ();
		letra++;
	}
	
}
