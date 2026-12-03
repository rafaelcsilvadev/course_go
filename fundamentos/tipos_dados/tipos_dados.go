package main

import (
	"errors"
	"fmt"
)

func main() {
	//int8, int16, int16, int32, int64 se diferem em tamanho de bits
	//int sozinho vai usar a arquitetura da máquina
	//uint unsined int (int apenas positivos) segua a convenção de bits

	var numero1 int64 = 100000000
	fmt.Println(numero1)

	var numero2 uint64 = 100000000
	fmt.Println(numero2)

	//alias
	//rune = int32
	var numero3 rune = 100000000
	fmt.Println(numero3)

	// byte = uint8
	var numero4 byte = 132
	fmt.Println(numero4)

	//float (não é usado implicitamente so com enferencia), float32, float64
	var numero5 float32 = 132.32
	fmt.Println(numero5)

	//sempre aspas duplas para string
	var str string = "Text"
	fmt.Println(str)

	//aspas simples mostra o numero da tabela asc
	char := 'B'
	fmt.Println(char)

	//no go todo o tipo de dado tem o valor 0 como padrão
	var text string
	fmt.Println(text)

	var num int
	fmt.Println(num)

	var booleano bool = true
	fmt.Println(booleano)

	var erro error = errors.New("Erro")
	fmt.Println(erro)

}
