package main

import "fmt"

func main() {
	var language string = "Go"
	var years int = 1
	isFun := true
	const goal = "Build backend skills"

	language = "JavaScript"
	years = 2026
	// var city string = "Shanghai" //  declared and not used: city
	// goal = "Build frontend skills" // This line will cause a compile-time error because 'goal' is a constant and cannot be reassigned.
	fmt.Println("language:", language)
	fmt.Println("years:", years)
	fmt.Println("isFun:", isFun)
	fmt.Println("goal:", goal)
}
