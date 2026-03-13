package main

import "fmt"

func main() {
	var courseName []string
	courseName = []string{"Java", "Python"}
	fmt.Println(courseName)
	courseName = append(courseName, "C", "PHP")
	fmt.Println(courseName)

	courseWeb := courseName[3:4]
	fmt.Println(courseWeb)

	courseWeb = courseName[:1]
	fmt.Println(courseWeb)
}
