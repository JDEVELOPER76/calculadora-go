package main

import "fmt"

// Sumar devuelve la suma de dos enteros.
func suma(a float64, b float64) float64 {
	return a + b
}

func main() {
	var num1 float64
	var num2 float64
	fmt.Println("Bienvenido a la calculadora basica Gg")
	fmt.Println("Ingresa el primer numero:")
	fmt.Scanln(&num1)
	fmt.Println("Ingresa el segundo numero:")
	fmt.Scanln(&num2)
	fmt.Print("La suma de ", num1)
	fmt.Print(" y ", num2)
	fmt.Println(" Es", suma(num1, num2))
}
