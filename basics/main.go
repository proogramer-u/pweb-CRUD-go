package main

import (
	"fmt"
)

func main() {
	// Variables
	avg, err := average([]int{80, 70, 90})
	if err != nil {
		fmt.Println("Error", err)
	} else {
		fmt.Println("Average", avg)
	}
	var name string = "Andi"
	age := 20 // short form: the type is inferred
	const university = "Universitas Contoh"
	fmt.Println(name, age, university)
	fmt.Printf("%s is %d years old\n", name, age)
	// Basic types
	var price float64 = 12500.50
	var active bool = true
	var count int = 3
	fmt.Println(price, active, count)
	// Zero values: a variable you do not set is never "undefined"
	var s string
	var n int
	var b bool
	fmt.Printf("%q %d %t\n", s, n, b)
	// if / else if / else
	score := 55
	if score >= 80 {
		fmt.Println("Grade A")
	} else if score >= 70 {
		fmt.Println("Grade B")
	} else if score >= 60 {
		fmt.Println("Grade C")
	} else {
		fmt.Println("Grade D")
	}
	// for: the only loop keyword in Go
	for i := 1; i <= 3; i++ {
		fmt.Println("Round", i)
	}
	// switch: no "break" needed
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	default:
		fmt.Println("Another day")
	}
	// calling functions
	fmt.Println(add(2, 3))
	q, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(q)
	}
}
func add(a int, b int) int {
	return a + b
}
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide %v by zero", a)
	}
	return a / b, nil
}

func average(scores []int) (float64, error) {
	if len(scores) == 0 {
		return 0, fmt.Errorf("The slice is empty")
	}
	total := 0

	for _, score := range scores {
		total += score
	}

	return float64(total) / float64(len(scores)), nil
}
