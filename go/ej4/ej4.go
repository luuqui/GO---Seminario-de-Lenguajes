package main

import "fmt"

func main() {
	suma := 0
	for i := 2; i <= 250; i += 2 {
		suma += i
	}

	fmt.Println("Valor de la suma: ", suma)
	sumaB := 0
	for i := 250; i >= 2; i -= 2 {
		sumaB += i
	}

	fmt.Println("Valor de la suma inversa: ", sumaB)

	const TOPE = 250
	sumaC := 0
	for i := 2; i <= TOPE; i += 2 {
		sumaC += i
	}
	fmt.Println("Suma con constante en bucle: ", sumaC)
}
