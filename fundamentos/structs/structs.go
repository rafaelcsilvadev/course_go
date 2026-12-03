//Structs é uma coleção de campos

package main

import "fmt"

type usuario struct {
	nome     string
	idade    uint8
	endereco endereco
}

type endereco struct {
	logadouro string
	numero    uint8
}

func main() {
	fmt.Println("Arquivo structs")

	var u usuario
	u.nome = "Ravi"
	u.idade = 12
	fmt.Println(u)

	u2 := usuario{
		"Ravi",
		1,
		endereco{
			"Ruo dos bobos",
			1,
		},
	}
	fmt.Println(u2)

	usuario3 := usuario{nome: "Ravi"}
	fmt.Println(usuario3)
}
