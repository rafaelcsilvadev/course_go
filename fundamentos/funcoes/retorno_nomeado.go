package main

import "fmt"

func calculosMatematicos2(n1, n2 int) (soma int, subtracao int) {
	soma = n1 + n2
	subtracao = n1 - n2
	return
}

func main() {
	soma, sub := calculosMatematicos2(3, 4)
	fmt.Println(soma, sub)
}
