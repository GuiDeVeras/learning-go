package main

import (
	"fmt"
)

type tipo int
var x tipo

func main() {
	fmt.Printf ("%d, %T, ", x, x)
	
	x = 42
	
	fmt.Printf ("%d\n", x)
}
