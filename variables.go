package main

import "fmt"

func main() {

    var a = "initial" // "var" declares a variable. No type written here, Go figures out from the
					// value that "a" is a string, and locks it in as a string from now on.
    fmt.Println(a)

    var b, c int = 1, 2 // you can declare multiple variables at once, Go infers these are integers from the values
    fmt.Println(b, c)

    var d = true // Go infers this is a bool ("true"/"false") from the value
    fmt.Println(d)

    var e int   // declared with NO value given — Go doesn't leave this "empty"/undefined,
				// it automatically fills it with the zero value for int, which is 0
    fmt.Println(e)

    f := "apple" // ":=" is shorthand for "declare + infer type" it is used ONLY when declaring
				// for the first time. Same result as "var f = "apple"", just shorter to type.
    fmt.Println(f)
}