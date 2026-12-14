package main

import (
	"fmt"
)

type tipo int
var x tipo
var y int

func main() {
	
	fmt.Printf ("%d, %T, ", x, x)
	
	x = 42
	
	fmt.Printf ("%d, ", x)
	
	y = int(x)
	
	fmt.Printf ("%d, %T\n", y, y)
}
