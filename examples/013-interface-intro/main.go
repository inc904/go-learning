package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Person struct {
	Name string
}

func (p Person) Speak() string {
	return "Hi, I am " + p.Name
}

type Robot struct {
	ID string
}

func (r Robot) Speak() string {
	return "System online: " + r.ID
}

func sayHello(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	person := Person{Name: "Jay"}
	robot := Robot{ID: "R-01"}

	sayHello(person)
	sayHello(robot)
}
