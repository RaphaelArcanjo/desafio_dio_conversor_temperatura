package main

import "fmt"

func main() {
	var temp_k float32

	fmt.Print("Digite uma temperatura em graus Kelvin: ")
	fmt.Scanln(&temp_k)
	temp_c := temp_k - 273

	fmt.Print("A temperatura ", temp_k, "K em Kelvin corresponde a ", temp_c, "°C em Celsius")
}
