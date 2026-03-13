package main

import "fmt"

var numberInt, numberInt2 int = 1000, 2000
var messageHello = "Hello World"

func main() {
	numberFloat := 10.10
	fmt.Println(numberInt)
	fmt.Println(numberInt2)
	fmt.Println(numberFloat)
	fmt.Println(float64(numberInt) + numberFloat)
	fmt.Println(messageHello + " XX")
	fmt.Println("TEST ", numberFloat)
}
