package main

import (
	"fmt"
	"strconv"
)

// A struct groups related fields: this is how we model one table row.
type Student struct {
	NIM   string
	Name  string
	Score int
}

// A method is a function attached to a type.
func (s Student) Grade() string {
	switch {
	case s.Score >= 80:
		return "A"
	case s.Score >= 70:
		return "B"
	default:
		return "C"
	}

}

func (s Student) Passed() bool {
	return s.Score >= 70
}

func main() {
	// slice: a list that can grow
	names := []string{"Andi", "Siti"}
	names = append(names, "Budi")
	fmt.Println(len(names), names[0])
	for i, n := range names {
		fmt.Println(i, n)
	}
	// map: key -> value
	majors := map[int]string{1: "Informatics", 2: "Information Systems"}
	majors[3] = "Computer Science"
	if m, ok := majors[2]; ok { // ok tells us whether the key exists
		fmt.Println("Found:", m)
	}
	delete(majors, 1)
	fmt.Println(len(majors))
	// a slice of structs
	students := []Student{
		{"2301001", "Andi", 85},
		{"2301002", "Siti", 72},
		{NIM: "2301003", Name: "Budi", Score: 60},
	}

	for _, s := range students {
		if s.Passed() {
			fmt.Println(s.Name, s.Grade())
		}
	}

	// pointer: lets a function change the original value
	rename(&students[0], "Andi Pratama")
	fmt.Println(students[0].Name)
	// errors are ordinary values
	n, err := strconv.Atoi("12a")
	if err != nil {
		fmt.Println("Not a number:", err)
	}
	n, _ = strconv.Atoi("42") // _ means "I ignore this value"
	fmt.Println(n + 1)
}
func rename(s *Student, newName string) {
	s.Name = newName
}
