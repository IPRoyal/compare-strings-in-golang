// IPRoyal Golang string compare examples
package main

import (
    "fmt"
)

func main() {
    var stringA = "John"
    var stringB = "john"

    if stringA < stringB {
        fmt.Println("John comes before john")
    } else {
        fmt.Println("John doesn't come before john")
    }
    // Result: John comes before john - uppercase letters come first

    stringA = "Johnny"
    stringB = "John Lennon"

    if stringA < stringB {
        fmt.Println("Johnny comes before John Lennon")
    } else {
        fmt.Println("Johnny doesn't come before John Lennon")
    }
    // Result: Johnny doesn't come before John Lennon - smaller words come first

    stringA = "10 John"
    stringB = "2 John"

    if stringA < stringB {
        fmt.Println("10 John comes before 2 John")
    } else {
        fmt.Println("10 John doesn't come before 2 John")
    }
    // Result: 10 John comes before 2 John - Even though 10 is bigger than 2, it is a dictionary comparison so 1 comes before 2
}
