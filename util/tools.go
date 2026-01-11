package utiltools

import "fmt"

func PrintHello() {
	fmt.Println("Hello, world!")
}

func Add(a, b int) int {
	return a + b
}

func Subtract(a, b int) int {
	return a - b
}

func Multiply(a, b int) int {
	return a * b
}

func Divide(a, b int) float64 {
	return float64(a) / float64(b)
}

func meta() {
	fmt.Println("This is a meta function.")
}
