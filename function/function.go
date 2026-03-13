package main

import "fmt"

func hello() {
	fmt.Println("Hello World")
}

func plus(value1 int, value2 int) int {
	return value1 + value2
}

func plus3value(value1, value2, value3 int) int {
	return value1 + value2 + value3
}

func plus4Float(value1 float32, value2 float32, value3 float32) float32 {
	return value1 + value2 + value3
}

func main() {
	hello()
	result := plus(100, 200)
	fmt.Println("Result : ", result)

	result2 := plus3value(2, 3, 9)
	fmt.Println("Result2 : ", result2)

	result3 := plus4Float(1.10, 2.23, 3.106)
	fmt.Println("Result3 : ", result3)
}
