package main

import "fmt"

func init() {
	//executa antes da main. 1 por arquivo
	fmt.Println("init")
}

func main() {
	fmt.Println("Função main")
}
