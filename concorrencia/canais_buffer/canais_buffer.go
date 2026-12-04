package main

import "fmt"

func main() {
	//canal é bloqueante caso esteja na mesma função sem um buffer
	canal := make(chan string, 2) // (<canal>, <capacidade do buffer>) é a capacidade do buffer, quantidade de dados que o canal pode receber

	canal <- "Olá Mundo!"
	canal <- "Programando em Go!"

	mensagem := <-canal
	mensagem2 := <-canal

	fmt.Println(mensagem, mensagem2)

}
