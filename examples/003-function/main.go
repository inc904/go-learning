package main

import "fmt"

func greet(name string) string {
	return "Hello, " + name
}

func add(a int, b int) int {
	return a + b
}

func splitFullName(fullName string) (string, string) {
	return "Jay", fullName
}

func main() {
	message := greet("Go Learner")
	sum := add(3, 5)
	firstName, lastName := splitFullName("OpenAI")

	fmt.Println("message:", message)
	fmt.Println("sum:", sum)
	fmt.Println("first name:", firstName)
	fmt.Println("last name:", lastName)
}
