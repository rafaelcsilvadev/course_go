package main

import "fmt"

// interface{} é tipo um any (já possui any no go)
func generica(interf interface{}) {
	fmt.Println("generica", interf)
}

func main() {
	generica(1)
	generica("teste")
}
