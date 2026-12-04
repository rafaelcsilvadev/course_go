package main

import "fmt"

func main() {
	func() {
		fmt.Println("Hola mundo")
	}()

	dois := func() int {
		return 2
	}()

	fmt.Println(dois)
}
