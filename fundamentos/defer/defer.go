package main

import "fmt"

func funcao1() {
	fmt.Println("Executando a função 1")
}

func funcao2() {
	fmt.Println("Executando a função 2")
}

func alunoEstaAprovado(n1, n2 float32) bool {
	defer fmt.Println("Média calculada")

	media := (n1 + n2) / 2

	if media >= 6 {
		return true
	}

	return false
}

func main() {
	// adiar para o ultimo momento possivel
	//defer funcao1()
	//funcao2()
	//defer seria um finaly que posso usar em qualquer funcao
	alunoEstaAprovado(6, 6)
}
