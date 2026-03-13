package main

import "fmt"

type person struct {
	id   int
	name string
	age  int
}

func main() {
	personList := []person{}

	person1 := person{
		id:   1,
		name: "John",
		age:  30,
	}

	person2 := person{
		id:   2,
		name: "Jane",
		age:  25,
	}

	person3 := person{
		id:   3,
		name: "Bob",
		age:  35,
	}

	personList = append(personList, person1, person2, person3)

	fmt.Println(personList)
}
