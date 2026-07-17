package main

import "fmt"

type User struct {
	Name   string
	Active bool
}

func (u User) introduce() string {
	return "I am " + u.Name
}

func (u *User) activate() {
	u.Active = true
}

func main() {
	user := User{Name: "Jay", Active: false}

	fmt.Println(user.introduce())
	fmt.Println("before active:", user.Active)

	user.activate()
	fmt.Println("after active:", user.Active)
}
