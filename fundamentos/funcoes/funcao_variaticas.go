package main

import "fmt"

func soma(numeros ...int) int {
	total := 0
	for _, numero := range numeros {
		total += numero
	}

	return total
}

func main() {
	// posso passar de 0 a N numeros
	//Não pode ter +1 varíaticos e ele tem que ser o ultimo parametro
	total := soma(1, 2, 3)
	fmt.Println(total)
}
