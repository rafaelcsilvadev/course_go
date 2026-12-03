package main

import "fmt"

//salva o endereço de memoria

func main() {
	//valores por copia
	var variavel1 int = 10
	var variavel2 int = variavel1

	fmt.Println(variavel1, variavel2)

	variavel1++
	fmt.Println(variavel1, variavel2)

	//valores por ponteiro
	//referencia de memoria
	//ponteiro estou passando o endereço da gaveta

	var variavel3 int //valor inteiro
	var ponteiro *int //endereço de memoria de um valor inteiro
	variavel3 = 100
	ponteiro = &variavel3            //variavel3 passara a mudar os ponteiros
	fmt.Println(variavel3, ponteiro) //para ver o dado use o *

	variavel3 = 150
	fmt.Println(variavel3, ponteiro)
	fmt.Println(variavel3, *ponteiro)

}
