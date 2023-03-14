package main

import "math"

func Resolve() float64{
return GetsQuare(tetris)
}

//place the tetris
func PlaceThetetris(tetris [][]string){
	
}

//get the size of square
func GetsQuare(tetris [][]string) float64 {
	return math.Ceil(math.Sqrt(float64(len(tetris)*4)))
}