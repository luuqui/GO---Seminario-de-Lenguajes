package main

import "fmt"

func divisionFloat(a, b float64) {
	var mayor, menor float64

	if a > b {
		mayor = a
		menor = b
	} else {
		mayor = b
		menor = a
	}

	resultado := mayor / menor
	fmt.Println("Resultado (float):", resultado)
}

func divisionUint(a, b uint) {
	var mayor, menor uint

	if a > b {
		mayor = a
		menor = b
	} else {
		mayor = b
		menor = a
	}

	if menor == 0 {
		fmt.Println("Error: división por cero")
		return
	}

	fmt.Println("Resultado (uint):", mayor/menor)
}

func divisionInt(a, b int) {
	var mayor, menor int

	if a > b {
		mayor = a
		menor = b
	} else {
		mayor = b
		menor = a
	}

	if menor == 0 {
		fmt.Println("Error: división por cero")
		return
	}

	fmt.Println("Resultado (int):", mayor/menor)
}

func main() {
	var a, b int
	fmt.Print("Ingrese dos enteros: ")
	fmt.Scan(&a, &b)
	divisionInt(a, b)

	var c, d uint
	fmt.Print("Ingrese dos uint: ")
	fmt.Scan(&c, &d)
	divisionUint(c, d)

	var e, f float64
	fmt.Print("Ingrese dos float: ")
	fmt.Scan(&e, &f)
	divisionFloat(e, f)
	//en float no se controla division por cero porque se ve Inf o NaN
}
