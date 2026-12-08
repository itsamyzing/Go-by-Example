package main

import (
	"fmt"
	"math"
)

// This constant is declared outside main(), at the "package level", so it's
// available to every function in this file, not just main(). It also has an
// explicit type (string) instead of letting Go infer it.
const s string = "constant"
const a int = 10 // This constant is declared outside main(), at the "package level", so it's
// available to every function in this file, not just main(). It also has an
// explicit type (int) instead of letting Go infer it.

func main() {
	fmt.Println("Prints the string declared outside main():", s)
	fmt.Println("Prints the int declared outside main():", a)

	const n = 500000000 // No type written here, this makes it an "untyped constant"
	// It's still a NUMBER, it just hasn't locked into a specific
	// number type (like int, int64, or float64) yet. Go picks whichever one
	// fits based on how it's actually used later on.

	const m = 2 * 100 // No type written here, this makes it an "untyped constant"
	// It's still a NUMBER, it just hasn't locked into a specific
	// number type (like int, int64, or float64) yet. Go picks whichever one
	// fits based on how it's actually used later on.
	fmt.Println("Prints 2 multiplied by 100:", m)

	const f string = "Hello, world!" // it has an explicit type (string) instead of letting Go infer it.
	fmt.Println("Prints the string:", f)

	const b int = 3 // it has an explicit type (int) instead of letting Go infer it.
	fmt.Println("Print the int:", b)

	const c float64 = 3.14 // it has an explicit type (float64) instead of letting Go infer it.
	fmt.Println("Prints the float64:", c)

	const d = 3e20 / n // 3e20 means 3 followed by 20 zeros
	// This line just divides that huge number by n, giving us: 600,000,000,000
	fmt.Println("Prints the untyped constant :", d) // prints the result above, shown as 6e+11 Go's shorthand for 600 billion
	// d is still "untyped" here, meaning it's a number but hasn't picked a
	// specific type yet (like int64 or float64) it gets decided later based on how it's used

	fmt.Println("Prints constant d as int64:", int64(d)) // d is still a flexible untyped number. Writing "int64(d)" is telling Go
	// which type you want it to become, so Go converts it that way.
	fmt.Println("Prints sine of n:", math.Sin(n)) // n is also still flexible. This time, math.Sin() itself only accepts a
	// float64, so Go knows what type is needed, and converts n automatically.
}

//int64 - A whole number (no decimals) that can be positive or negative, using 64 bits of space
//float64 - A number that can have decimals, using 64 bits of space
