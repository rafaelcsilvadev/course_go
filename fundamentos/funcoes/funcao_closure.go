package main

import "fmt"

func closure() func() {
	text := "Dentro da função closure"

	funcao := func() {
		fmt.Println(text)
	}

	return funcao
}

func main() {
	texto := "Dentro da função main"
	fmt.Println(texto)

	funcaoNova := closure()
	funcaoNova()
}
