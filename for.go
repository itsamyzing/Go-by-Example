package main

import "fmt"

func main() {

	// Go doesn't have a separate "while" keyword like other languages do.
	// Instead, you write a normal "for" loop but leave out the start and step parts,
	// keeping just the condition. This makes it behave exactly like a while loop.
	fmt.Println("Counting from 1 to 3:")
	i := 1       // i is declared outside the loop, so it exists after the loop ends
	for i <= 3 { // i is only available inside this for loop, it doesn't exist outside of it
		fmt.Println(i) // prints 1, 2, 3
		i = i + 1      // Takes i's current value, adds 1 to it, then stores that new result back into i.
	}

	fmt.Println("Break example:")
	g := "good"       // g is declared outside the loop, so it exists after the loop ends
	for g == "good" { // this loop will run because g is equal to "good"
		fmt.Println("this will print good") // this line will run because the loop condition is true
		break                               // break stops the loop, so this only actually runs once
	}

	fmt.Println("reassigning condition variable instead of break (b):")
	b := "bad"       // b is declared outside the loop, so it exists after the loop ends
	for b == "bad" { // this loop will run because b is equal to "bad"
		fmt.Println("this will print bad") // this line will run because the loop condition is true
		b = "finished"                     // this changes b to "finished", so the loop condition is no longer true
	}
	// A counting loop, same shape as JS/TS: start; condition; step. starts at 0, keeps going while j < 3,
	// and adds 1 to j each time.

	fmt.Println("Counting loop:")
	for j := 0; j < 3; j++ { // j is only available inside this for loop, it doesn't exist outside of it
		fmt.Println(j) // prints 0, 1, 2
	}

	fmt.Println("Range over a plain number:")
	// range 3 here just means count from 0 up to (not including) 3, so 0, 1, 2.
	// No slice/array needed, Go's shorthand for a simple counted loop.
	for i := range 3 { // i is only available inside this for loop, it doesn't exist outside of it
		fmt.Println("range", i) // prints "range 0", "range 1", "range 2"
	}

	fmt.Println("Infinite loop example:")
	for { // for with nothing after it means "loop forever" (or until you break out of it)
		fmt.Println("loop") // prints "loop" once
		break               // break stops the loop, so this only actually runs once
	}

	fmt.Println("Looping through even numbers:")
	for n := range 6 { // Loops through 0, 1, 2, 3, 4, 5
		if n%2 == 0 { // if n is even (divides evenly by 2), skip to the next number. so if it is even, do nothing
			continue // skip the rest of this loop and go to the next number
		}
		fmt.Println(n) // so only ODD numbers actually get printed: 1, 3, 5
	}

	fmt.Println("Skip 'y' example:")
	for a, c := range "happy" {
		if c == 'y' { // if c is 'y', print it. so if it is 'y', do nothing.
			// 'y' is a rune (character stored as a number) and is written in single quotes, not double quotes
			continue // skip the rest of this loop and go to the next number
		}
		fmt.Println(a, string(c)) // so all letters except 'y' actually get printed: 0 h, 1 a, 2 p, 3 p
	}

	fmt.Println("Looping through 'computer' and skipping 1:")
	for o := range "computer" { // Loops through 0, 1, 2, 3, 4, 5, 6, 7
		if o == 1 { // if o is 1, skip to the next number. so if it is 1, do nothing
			continue // skip the rest of this loop and go to the next number
		}
		fmt.Println(o) // so all numbers except 1 actually get printed: 0, 2, 3, 4, 5, 6, 7
	}

	fmt.Println("Range over a slice of fruits:")
	fruits := []string{"apple", "banana", "cherry"} // a slice of strings, like an array
	for i, fruit := range fruits {                  // "range" here gives us both the index (i) and the value (fruit)
		fmt.Println(i, fruit) // prints the index and the fruit at that index
	}

	fmt.Println("Range over a string with runes:")
	for i, c := range "amy" { // range over a string gives back the position (i) and a NUMBER for each letter (c)
		fmt.Println(i, c) // prints the position and that number, not the actual letter
	} //actually printed is 0 97, 1 109, 2 121 because those numbers are the ASCII values for a, m, and y
	// which are worked out by 97 for a, 97+12 for m, 97+24 for y

	fmt.Println("Looping through 'abc123!' and checking for invalid characters:")
	password := "abc123!"        // a string with letters, numbers, and a symbol
	for _, c := range password { // range over a string gives back the position (i) and a NUMBER for each letter (c)
		fmt.Println(c) // prints the number for each character on seperate lines, not the actual
		// character 97(a), 98(b), 99(c), 49(1), 50(2), 51(3), 33(!)
		if c < '0' || c > 'z' { // checking the character's numeric range
			fmt.Println("invalid character found") // prints this as the character (!) in the password is outside the range of 0-9, A-Z, a-z
		}
	}
}
