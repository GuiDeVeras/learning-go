package main

import (
	"fmt"
)

func main() {


	var s = make([]int, 10)
	
	for i := 0; i < 10; i++ {
		s[i] = i;
	}
	
	fmt.Println(s[:4]);
	fmt.Println(s[5:]);
	fmt.Println(s[2:8])
	fmt.Println(s[3:10]);
	fmt.Println(s[3:len(s)]);

}
