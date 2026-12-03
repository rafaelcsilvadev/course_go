//go trabalha com modulos que são conjustos de pacostes
//$go build cria o binário e $./<binario> roda ele
//não necessáriamente o pacote tem que ter o nome do diretório
//public (função com letras minusculas) private (funções com letras minusculas)
//$go install cria um executavel onde o go está instalado
//instalar pacotes $go get <pacote repositorio>
//$go mod tidy remove pacotes não usados

package main

import (
	"fmt"
	"modulo/auxiliar"

	"github.com/badoux/checkmail"
)

func main() {
	fmt.Printf("Escrevendo do arquivo main\n")
	auxiliar.Escrever()

	erro := checkmail.ValidateFormat("rafa@gmail.com")
	fmt.Println(erro)
}
