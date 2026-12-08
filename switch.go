package main

import (
	"fmt"  // fmt is a package that provides functionality for formatted input/output operations
	"time" // time is a package that provides functionality for measuring and displaying time
)

func main() {
	//switch is a shorter way to write a sequence of if/else statements
	//It runs the first case that evaluates to true and then breaks automatically
	fmt.Println("Prints the number 2 as a string:")
	i := 2 // switch cases evaluate from top to bottom, so the first one that
	// evaluates to true will run
	fmt.Print("Write ", i, " as ") // this is a print statement, not a switch case, so it will
	// always run before the switch cases are evaluated
	switch i { // switch statement starts here
	case 1: // first case, checks if i == 1
		fmt.Println("one")
	case 2: // second case, checks if i == 2
		fmt.Println("two")
	case 3: //	third case, checks if i == 3
		fmt.Println("three")
	}

	fmt.Println("Checks if it is the weekend or a weekday:")
	switch time.Now().Weekday() { // switch statement that checks the current day of the week
	case time.Saturday, time.Sunday: // first case, checks if it's Saturday or Sunday
		fmt.Println("It's the weekend")
	default: // default case means it runs if none of the above cases are true
		fmt.Println("It's a weekday")
	}

	fmt.Println("Checks if it is before or after noon:")
	t := time.Now() // switch statement that checks the current time of day
	switch {
	case t.Hour() < 12: // first case, checks if it's before noon
		fmt.Println("It's before noon")
	default: // default case means it runs if none of the above cases are true
		fmt.Println("It's after noon")
	}

	fmt.Println("Checks the type of a variable:")
	whatAmI := func(i any) { // switch statement that checks the type of the variable i
		switch t := i.(type) { // type switch, checks the type of i and assigns it to t
		case bool: // first case, checks if i is a bool
			fmt.Println("I'm a bool")
		case int: // second case, checks if i is an int
			fmt.Println("I'm an int")
		case string: // third case, checks if i is a string
			fmt.Println("I'm a string")
		default: // default case means it runs if none of the above cases are true
			fmt.Printf("Don't know type %T\n", t)
		}
	}
	whatAmI(true)  // i = true inside the function → switch checks its type → bool → prints "I'm a bool"
	whatAmI(1)     // i = 1 inside the function → switch checks its type → int → prints "I'm an int"
	whatAmI("hey") // i = "hey" inside the function → switch checks its type → string →
	// prints "Don't know type string"
	whatAmI(4.5) // i = 4.5 inside the function → switch checks its type → float64 → prints "Don't know type float64"

	fmt.Println("Checks if the day is a weekday or weekend:")
	day := "Wed" // switch statement that checks the value of the variable day
	switch day { // switch statement starts here
	case "Mon", "Tue", "Wed", "Thu", "Fri": // first case, checks if day is a weekday
		fmt.Println("weekday")
	case "Sat", "Sun": // second case, checks if day is a weekend
		fmt.Println("weekend")
	}
}
