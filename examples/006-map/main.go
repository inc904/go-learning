package main

import "fmt"

func main() {
	userAges := map[string]int{
		"Jay": 28,
		"Ada": 31,
	}

	userAges["Tom"] = 26

	fmt.Println("all users:", userAges)
	fmt.Println("Jay age:", userAges["Jay"])

	age, exists := userAges["Bob"]
	fmt.Println("Bob exists:", exists, "age:", age)

	delete(userAges, "Tom")
	fmt.Println("after delete:", userAges)
}
