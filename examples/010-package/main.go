package main

import (
	"fmt"
	"lesson010/profile"
)

func main() {
	user := profile.NewUser("Jay", "Go Learner")
	fmt.Println(user.Introduce())
}
