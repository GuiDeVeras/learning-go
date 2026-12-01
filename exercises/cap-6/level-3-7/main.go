package main

import (
	"fmt"
)

func main () {

	x := 7;
	switch {
		case x % 2 == 0:
			fmt.Println ("É par\n");
		case x > 5:
			fmt.Println ("Maior que cinco");
		case x % 3 == 0:
			fmt.Println ("Multiplo de três\n");
	}
	
	esportefavorito := "Programação competitiva";
	
	switch esportefavorito {
		case "Basquete":
			fmt.Println ("Gol!");
		case "Futebol":
			fmt.Println ("Cesta!");
		case "Programação competitiva":
			fmt.Println ("A melhor decisão");
	}
	
}
