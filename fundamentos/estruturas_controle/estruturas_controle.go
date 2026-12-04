package main

import "fmt"

func main() {
	numero := 10
	//if init inicia uma variavel no if. limita a variavel ao escopo do if
	if outroNumero := numero; outroNumero > 0 {
		fmt.Println("Numero maior que 0")
	} else {
		fmt.Println("Numero maior que 0")
	}
}
