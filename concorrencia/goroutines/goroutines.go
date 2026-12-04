package main

import (
	"fmt"
	"time"
)

func main() {
	// CONCORRENCIA != PARALELISMO 

	go escrever("Olá Mundo") //goroutine (executa sem esperar finalizar para executar o resto)
	escrever("Programando em Go") //tem que ter uma função sem go
}

func escrever(text string) {
	for {
		fmt.Println(text)
		time.Sleep(time.Second * 1)
	}
}
