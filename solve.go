package main

import "math"

func Resolve() int{
return GetsQuare(tetris)
}

//place the tetris


//get the size of square
func GetsQuare(tetris [][]string) int {
	return int(math.Sqrt(float64(len(tetris)*4)))
}