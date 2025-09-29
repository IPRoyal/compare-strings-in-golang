package main

import (
    "fmt"
    "strings"
)

func main() {
    var stringA = "John"
    var stringB = "John"

    fmt.Println(strings.Compare(stringA, stringB))
    // Result: 0 - both are equal

    stringA = "John"
    stringB = "john"

    fmt.Println(strings.Compare(stringA, stringB))
    // Result: -1 - John comes first in the dictionary

    stringA = "Johnny"
    stringB = "John Lennon"

    fmt.Println(strings.Compare(stringA, stringB))
    // Result: 1 - John Lennon comes first in the dictionary

    stringA = "10 John"
    stringB = "2 John"

    fmt.Println(strings.Compare(stringA, stringB))
    // Result: -1 - 10 John comes first in the dictionary

}
