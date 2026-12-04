package main

import "fmt"

//sempre estao associados a algo

type usuario struct {
	nome  string
	idade uint8
}

// metodo. todos os usuarios tem um metodo salvar
// u pode ser qualquer nome o que importa é o tipo
func (u usuario) salvar() {
	fmt.Println("salvar")
}

func (u usuario) maiorDeIdade() bool {
	return u.idade >= 18
}

func (u *usuario) fazerAniversario() {
	u.idade++
}

func main() {
	usuario1 := usuario{"Usuario 1", 20}
	fmt.Println(usuario1)
	usuario1.salvar()
	fmt.Println(usuario1.idade)

	usuario2 := usuario{"Usuario 2", 20}
	fmt.Println(usuario2.maiorDeIdade())
	usuario2.fazerAniversario()
	fmt.Println(usuario2.idade)

}
