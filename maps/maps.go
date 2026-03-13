package main

import "fmt"

var product = make(map[string]float64)

func main() {
	fmt.Println("Product: ", product)

	product["Macbook"] = 4000
	product["iPad"] = 20000
	product["iPhone"] = 30000
	fmt.Println("Product: ", product)

	// delete
	delete(product, "iPad")
	fmt.Println("Product: ", product)

	// update
	product["iPhone"] = 23000
	fmt.Println("Product: ", product)

	value1 := product["iPhone"]
	fmt.Println("Value1 = ", value1)

	courseName := map[string]string{"101": "Java", "102": "PHP"}
	fmt.Println("couseName = ", courseName)

}
