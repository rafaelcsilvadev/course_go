package main

import (
	"fmt"
	"time"
)

func main() {
	canal := make(chan string)

	go escrever("Olá Mundo!", canal)

	/*
	for {
		mensagem, aberto := <-canal //usando o valor do canal
		if !aberto {
			break //sair do loop
		}
		fmt.Println(mensagem)
	}
		*/

	for messagem := range canal {
		fmt.Println(messagem)
	}

}

func escrever(texto string, canal chan string) {
	for i := 0; i < 5; i++ {
		canal <- texto //mandando valor pro canal
		time.Sleep(time.Second * 1)
	}

	close(canal) //fechar o canal
}
