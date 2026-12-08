package main

import "fmt"

func main() {

    fmt.Println("Prints the string 'go' + 'lang':", "go" + "lang") // + joins two strings together, same as JS/Python

    fmt.Println("Prints the result of 1+1:", 1+1) // normal addition — prints: 1+1 = 2
    fmt.Println("Prints the result of 7.0/3.0:", 7.0/3.0) // normal division — prints: 7.0/3.0 = 2.3333333333333335

    fmt.Println("Prints the result of true && false:", true && false) // AND is true only if BOTH sides are true. Prints: false
    fmt.Println("Prints the result of true || false:", true || false) // OR is true if AT LEAST ONE side is true. Prints: true
    fmt.Println("Prints the result of !true:", !true) // NOT is true if the operand is false. Prints: false
    fmt.Println("Prints the result of !false:", !false) // NOT is true if the operand is false. Prints: true
    fmt.Println("Prints the result of 7 == 7:", 7 == 7 ) // equality is true if both sides are equal. Prints: true
}