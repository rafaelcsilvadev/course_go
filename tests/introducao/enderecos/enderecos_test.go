//Teste de unidade
//t.Run() é o describe
//t.Run("Retangulo", func(t *testing.T){}))

package enderecos

import "testing"

type cenarioDeTeste struct {
	enderecoInserido string
	retornoEsperado string
}

func TestTipoDeEndereco(t *testing.T) {
	t.Parallel() //permite os testes rodarem em paralelo. todas as funções com esse t.Parallel

	cenariosDeTeste := []cenarioDeTeste {
		{"rua ABC", "rua"},
		{"avenida ABC", "avenida"},
		{"rodovia ABC", "rodovia"},
		{"praça ABC", "invalido"},
		{"estrada ABC", "estrada"},		
	}

	for _, cenario := range cenariosDeTeste {
		tipoDeEnderecoRecebido := TipoEndereco((cenario.enderecoInserido))
		if tipoDeEnderecoRecebido !=  cenario.retornoEsperado {
			t.Errorf("O tipo recebido %s é diferente do esperado %s", 
			tipoDeEnderecoRecebido, cenario.retornoEsperado)
		}
	}


}
