package main

import "fmt"

func main() {
	var array1 [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println(array1)

	array1[1] = 25
	fmt.Println(array1)

	array2 := [5]int{10, 20, 30, 40, 50}
	fmt.Println(array2)

	//deixa do tamnho de acordo com a quantidade de dados apresentados
	array3 := [...]int{1, 2, 3, 4, 5}
	fmt.Println(array3)

	slice := []int{1, 2, 3, 4, 5}
	fmt.Println(slice)

	slice = append(slice, 18)
	fmt.Println(slice)

	//1 inclusivo 3 exclusivo
	slice2 := array2[1:3]
	fmt.Println(slice2)

	//funciona como um ponteiro, a troca acontece mesmo fora de ordem
	array2[1] = 100
	fmt.Println(slice2)

	//se estourar a capacidade ele aumenta automaticamente
	//se não passar o utimo parametro a capacidade fica igual ao length
	//tipo, tamanho, capacidade
	slice3 := make([]int, 3, 5)
	fmt.Println(slice3)
	fmt.Println(len(slice3)) //length
	fmt.Println(cap(slice3)) //capacidade

}
