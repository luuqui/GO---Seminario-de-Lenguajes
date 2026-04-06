package main

import (
	"fmt"
	"math"
)

func obtenerValor(x int) int {
	switch {
	case x < -18:
		return -x
	case x >= -18 && x <= -1:
		return x % 4
	case x >= 1 && x < 20:
		return x * x
	case x >= 20:
		return -x
	}
	return 0

	//se puede reescribir con if-else
}

func obetenerValorDecimal(x float64) float64 {
	switch {
	case x < -18:
		return math.Abs(x)
	case x >= -18 && x <= -1:
		return math.Mod(x, 4)
	case x >= 1 && x < 20:
		return math.Pow(x, 2)
	case x >= 20:
		return -x
	}
	return 0
}

func main() {
	var nro int
	var nroDec float64

	fmt.Print("Ingrese un nro: ")
	fmt.Scan(&nro)

	resultado := obtenerValor(nro)
	fmt.Println("Resultado: ", resultado)

	fmt.Println("Ingrese un nro decimal: ")
	fmt.Scan(&nroDec)

	resultadoDec := obetenerValorDecimal(nroDec)
	fmt.Println("Resultado valor decimal: ", resultadoDec)
}
