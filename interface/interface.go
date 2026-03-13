package main

import "fmt"

type geometry interface {
	area() float64
	perimeter() float64
}

type circle struct {
	radius float64
}

type rectangle struct {
	width  float64
	height float64
}

func (r rectangle) area() float64 {
	return r.width * r.height
}

func (r rectangle) perimeter() float64 {
	return 2 * (r.width + r.height)
}

func (c circle) area() float64 {
	return 3.14 * c.radius * c.radius
}

func (c circle) perimeter() float64 {
	return 2 * 3.14 * c.radius
}

func main() {
	r := rectangle{
		width:  10,
		height: 20,
	}

	c := circle{
		radius: 10,
	}

	fmt.Println(r.area())
	fmt.Println(r.perimeter())
	fmt.Println(c.area())
	fmt.Println(c.perimeter())

}
