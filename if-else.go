package main

import "fmt"

func main() { //can have an if statement without an else, but not an else without an
	//if same as TS, JS, Python, etc.

    fmt.Println("Checking if 7 is even or odd:")
	// % is the modulo operator, it gives the remainder after dividing.
	// 7 % 2 == 0 checks does 7 divide evenly by 2 with nothing left over
	if 7%2 == 0 {
		fmt.Println("7 is even")
	} else {
		fmt.Println("7 is odd")
	}

    fmt.Println("Checking if 8 is divisible by 4:")
	// checking if 8 divides evenly by 4
	if 8%4 == 0 {
		fmt.Println("8 is divisible by 4")
	}

    fmt.Println("Checking if either 8 or 7 is even:")
	// || means OR, this is true if either side is true
	if 8%2 == 0 || 7%2 == 0 { // checks if either 8 or 7 is even
		fmt.Println("either 8 or 7 are even")
	}

    fmt.Println("Checking if both 3 and 7 are even:")
    // && means AND, this is true if both sides are true
    if 3%2 == 0 && 7%2 == 0 { // checks if both 3 and 7 are even
        fmt.Println("both 3 and 7 are even")
    } else { // this else block runs since both 3 and 7 are not even
        fmt.Println("either 3 or 7 is odd")
    }

    fmt.Println("Checking if 4 is even:")
    if 4%2 == 0 { // checks if 4 is even
        fmt.Println("4 is even")
    }

    fmt.Println("Checking if 5 is odd:")
    if 6%2 != 0 { // checks if 6 is NOT even
        fmt.Println("6 is odd")
    } else { // this else block runs since 6 IS even
        fmt.Println("6 is even")
    }

    fmt.Println("Checking if 10 is even or odd:")
    if 10%2 == 1 { // checks if 10 is odd
        fmt.Println("10 is odd")
    } else { // this else block runs since 10 is NOT odd
        fmt.Println("10 is even")
    }

    fmt.Println("Checking if 9 is has multiple digits:")
	// you can declare a variable right inside an "if" before the condition
	// separated by a semicolon. "num" only exists inside this if/else block.
	if num := 9; num < 0 { // declaring a variable inside an if statement, and checking if
        // it is less than 0
		fmt.Println(num, "is negative")
	} else if num < 10 { // if the variable is not less than 0, this else if block will run
		fmt.Println(num, "has 1 digit")
	} else { // if the variable is not less than 0 or 10 this else block will run
		fmt.Println(num, "has multiple digits")
	}

    fmt.Println("Checking if name is 'Amy' or 'Sam':")
	if name := "Amy"; name == "Sam" { // declaring a variable inside an if statement, and checking if
		// it equals "Sam"
		fmt.Println("Hello, Amy!")
	} else { // if the variable does not equal "Sam", this else block will run
		fmt.Println("Hello, stranger!")
	}

    fmt.Println("Checking if age is less than 18, between 18 and 65, or greater than 65:")
    if age := 14; age < 18 { // declaring a variable inside an if statement, and checking if
        // it is less than 18
        fmt.Println("You are a child.")
    } else if age < 65 { // if the variable is not less than 18, this else if block will run
        fmt.Println("You are an adult.")
    } else { // if the variable is not less than 18 or 65 this else block will run
        fmt.Println("You are an adult.")
    }

    fmt.Println("Checking if Monday is Wednesday:")
    if day := "Mon"; day == "Wed" { // day is actually "Mon" but I am checking: is it "Wed"
        fmt.Println("It's Wednesday!") // won't run since day is "Mon", not "Wed"
    } else { // this runs statement runs since today isn't Wednesday
        fmt.Println("It's not Wednesday")
    }

    if stock := 0; stock != 0 { // checks if stock is NOT equal to 0
        fmt.Println("Item is in stock") // won't run since stock IS equal to 0
    } else { // this runs since stock IS equal to 0
        fmt.Println("Item is out of stock")
    }
}
