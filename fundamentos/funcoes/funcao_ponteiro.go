package main

import "fmt"

func inverterSinal(numero int) int {
	return numero * -1 //parametro por copia
}

func inverterSinalComPonteiro(numero *int) {
	*numero = *numero * -1 //parametro por referencia
}

func main() {
	//ponteiro modifica o valor original ao invés de criar uma copia
	numero := 20
	numeroInvertido := inverterSinal(numero)
	fmt.Println(numeroInvertido)
	fmt.Println(numero)

	novoNumero := 40
	fmt.Println(novoNumero)
	inverterSinalComPonteiro(&novoNumero)
	fmt.Println(novoNumero)
}
