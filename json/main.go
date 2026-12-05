package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
)

type cachorro struct {
	Nome string `json:"nome"` //representação da chave num json //se quiser esconder a tag põem um "-"
	Raca string `json:"raca"`
	Idade uint  `json:"idade"`
}

func main(){
	c := cachorro{"Rex", "Dalmata", 3}
	fmt.Println(c)

	cachorroEmJson, erro := json.Marshal(c) //converte struct para json
	if erro != nil {
		log.Fatal(erro)
	}

	fmt.Println(cachorroEmJson)

	fmt.Println(bytes.NewBuffer(cachorroEmJson))

	cachorroEmJsonString := `{"nome":"Rex","raca":"Dalmata","idade":3}`

	var c2 cachorro
	
	if erro := json.Unmarshal([]byte(cachorroEmJsonString), &c2); erro != nil {
		log.Fatal(erro)
	}

	fmt.Println(c)
}