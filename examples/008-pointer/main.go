package main

import "fmt"

type Counter struct {
	Value int
}

func increase(counter *Counter) {
	counter.Value++
}

func main() {
	counter := Counter{Value: 1}

	fmt.Println("before:", counter.Value)
	increase(&counter)
	fmt.Println("after:", counter.Value)
}
