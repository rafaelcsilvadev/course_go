package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	//Estrategia para sincronizar goroutines

	var waitGroup sync.WaitGroup 

	waitGroup.Add(2)

	go func ()  {
		escrever("Olá Mundo")
		waitGroup.Done()
	}()

	go func ()  {
		escrever("Programando em Go")
		waitGroup.Done()
	}()

	waitGroup.Wait()

}

func escrever(text string) {
	for i := 0; i < 5; i++ {
		fmt.Println(text)
		time.Sleep(time.Second * 1)
	}
}
