package main

import (
    "fmt"
    "strings"
)

func main() {
    var stringA = "The Beatles were an amazing band"
    var stringB = "John"

    fmt.Println(strings.Contains(stringA, stringB))
    // Result: false

    stringA = "The Beatles were: John, Paul, George, Ringo"
    stringB = "John"

    fmt.Println(strings.Contains(stringA, stringB))
    // Result: true

    stringA = "The Beatles were: John, Paul, George, Ringo"
    stringB = "john"

    fmt.Println(strings.Contains(stringA, stringB))
    // Result: false

}
