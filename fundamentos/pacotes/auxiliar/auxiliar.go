package auxiliar

import "fmt"

// É recomendável ter comentários nas funções do Go
// Escreve uma mensagem na tela
func Escrever() {
	fmt.Printf("Escrevendo do pacote auxiliar\n")

	//Posso usar funções privadas no mesmo pacote
	escrever2()
}
