package main

import "fmt"

func main() {

	var a [5]int                   // declares an array of 5 integers, all initialized to 0 if nothing is declared
	fmt.Println("Empty array:", a) // prints the array, which is [0 0 0 0 0]

	a[4] = 100                                     // sets the value at position 4 (the last slot) to 100
	fmt.Println("Array after setting index 4:", a) // prints the whole array, showing the change: [0 0 0 0 100] which
	// changes the position if the 5th (4) int [0 1 2 3 4]
	fmt.Println("Value at index 4:", a[4]) // shows the array with position 4 now set to 100: [0 0 0 0 100]

	fmt.Println("Length of array:", len(a)) // len() is a built-in function that returns how many slots an
	// array/slice has (5 here)

	b := [5]int{6, 7, 8, 9, 5} // array has length of 5 and values declared
	fmt.Println("Array b:", b) // prints the array with all the values

	b = [...]int{1, 2, 3, 4, 5} // "[...]" tells Go to count the values given (5 of them) and use that as
	// the array's size automatically, instead of writing "[5]" yourself.
	// This replaces b's previous contents with a new array: [1 2 3 4 5]
	fmt.Println("Array b (auto-sized with ...):", b) // prints [1 2 3 4 5]

	// this is a "keyed" literal: each value can name its own index with "idx: value".
	// 100 has no index, so it goes at 0. "3: 400" explicitly puts 400 at index 3.
	// 500 has no index either, so it continues from the last used index + 1, landing at 4.
	// indexes 1 and 2 are never set, so they stay at the zero value (0).
	// [...] sizes the array to fit the highest index used (3), so length is 4+1 = 5.
	b = [...]int{100, 3: 400, 500}
	fmt.Println("Array with keyed indices:", b) // prints [100 0 0 400 500]

	// [2][3]int is a 2D array: 2 rows, each row an array of 3 ints (a 2x3 grid)
	var twoD [2][3]int
	for i := range 2 { // range over an int (Go 1.22+) loops i from 0 to 1
		for j := range 3 { // loops j from 0 to 2
			twoD[i][j] = i + j // set each cell to the sum of its row + column index
		}
	}
	fmt.Println("2D array (built with loop):", twoD) // prints [[0 1 2] [1 2 3]]

	// same 2x3 grid, but declared directly: one {} per row
	twoD = [2][3]int{ // create and initialise multi-dimensional arrays at once too
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("2D array (built with literal):", twoD) // prints [[1 2 3] [1 2 3]]
}
