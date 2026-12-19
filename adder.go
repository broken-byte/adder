// Package adder uses the learnings made in Chapter 10 of the Learning Go Book.
//
// to create a publicly exported module available on https://github.com
package adder

// Add adds up two numbers and returns the result.
//
// Please see https://www.mathsisfun.com/numbers/addition.html for more info on
// the mathematics behind addition.
func Add(x, y int) int {
	return x + y
}
