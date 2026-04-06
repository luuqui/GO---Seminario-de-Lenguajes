package main

import "fmt"

func main() {
	/* integers */
	var zz int = 0xA
	x := 10
	var z int = x
	var y int8 = int8(x + 1)
	const n = 5001
	const c int = 5001
	/* float */
	var e float32 = 6
	var f float32 = e

	fmt.Println("zz: ", zz)
	fmt.Println("z: ", z)
	fmt.Println("y: ", y)
	fmt.Println("n: ", n)
	fmt.Println("c: ", c)
	fmt.Println("e: ", e)
	fmt.Println("f: ", f)
}
