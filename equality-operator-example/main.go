package main

import (
	"fmt"
	"strings"
)

func main() {
	var stringA = "John"
	var stringB = "Paul"

	if stringA == stringB {
		fmt.Println("John is Paul")
	} else {
		fmt.Println("John isn't Paul")
	}
	// Result: John isn't Paul

	stringA = "John"
	stringB = "john"
	if stringA == stringB {
		fmt.Println("John is john")
	} else {
		fmt.Println("John isn't john")
	}
	// Result: John isn't john

	stringA = "John"
	stringB = "john"
	if strings.ToLower(stringA) == strings.ToLower(stringB) {
		fmt.Println("John is john when converted to lowercase")
	} else {
		fmt.Println("John isn't john when converted to lowercase")
	}
	// Result: John is john when converted to lowercase

	stringA = "John"
	stringB = "John Lennon"
	if len(stringA) == len(stringB) {
		if stringA == stringB {
			fmt.Println("The sizes are the same, but John isn't John Lennon")
		} else {
			fmt.Println("The sizes are the same, and John is John Lennon")
		}
	} else {
		fmt.Println("The sizes are different")
	}
	// Result: The sizes are different
}
