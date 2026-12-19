// Package adder uses the learnings made in Chapter 10 of the Learning Go Book.
//
// to create a publicly exported module available on https://github.com
package adder

import "golang.org/x/exp/constraints"

// Number combines all integer and floating point types
type Number interface {
	constraints.Integer | constraints.Float
}

// Add adds up two numbers and returns the result.
//
// Please see https://www.mathsisfun.com/numbers/addition.html for more info on
// the mathematics behind addition.
func Add[T Number](x, y T) T {
	return x + y
}
