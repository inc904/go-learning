package main

import "fmt"

type Student struct {
	Name   string
	Age    int
	Active bool
}

func main() {
	student := Student{
		Name:   "Jay",
		Age:    28,
		Active: true,
	}

	fmt.Println("student:", student)
	fmt.Println("name:", student.Name)

	student.Age = 29
	fmt.Println("updated age:", student.Age)
}
