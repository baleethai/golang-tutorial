package main

import "fmt"

var input string
var colorCode string

func main() {
	fmt.Scan(&input)

	switch input {
	case "blue":
		fmt.Println("#0000FF")
	case "red":
		fmt.Println("#")
	default:
		fmt.Println("No color")
	}
}
