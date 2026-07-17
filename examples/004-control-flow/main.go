package main

import "fmt"

func scoreLevel(score int) string {
	if score >= 90 {
		return "excellent"
	}

	if score >= 60 {
		return "pass"
	}

	return "need more practice"
}

func dayType(day string) string {
	switch day {
	case "Saturday", "Sunday":
		return "weekend"
	default:
		return "workday"
	}
}

func countToFive() {
	for i := 1; i <= 5; i++ {
		fmt.Println("count:", i)
	}
}

func main() {
	fmt.Println("score 95:", scoreLevel(95))
	fmt.Println("score 70:", scoreLevel(70))
	fmt.Println("day type:", dayType("Sunday"))

	countToFive()
}
