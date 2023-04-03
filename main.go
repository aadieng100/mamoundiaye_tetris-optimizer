package main

import (
	"fmt"
	"os"
	"strings"
)

//********************AFTER TRAITEMENT OF TRETRIS******************
var tetris, err = GetTetris("")

func main() {

	if err != "" {
		fmt.Println("\033[31m",err,"\033[0m")
		return
	}
	data:=Resolve(tetris)
	Printsquaretetris(data)
	fmt.Println("EMPTY PONIT NUMBER: ",CountPoint(data))
	fmt.Println("")
}

//*******************PRINT THE SQUARE AFTER PLACE ALL TETRIS********************
func Printsquaretetris(squaretetris [][]rune) {
	tt := []string{}
	for _, v := range squaretetris {
		s := ""
		for _, y := range v {
			s += string(y)
		}
		tt = append(tt, s)
	}
	fmt.Println(strings.Join(tt, "\n"))
}

//*********************COUNT EMPTY POINT AFTER PLACE ALL TETRIS*****************
func CountPoint(t [][]rune) int {
	i := 0
	for _, v := range t {
		for _, y := range v {
			if y == '.' {
				i++
			}
		}
	}
	return i
}

//*************MANAGE ERROR****************
func Error(err error) {
	if err != nil {
		fmt.Println("\033[31mERROR FILE: THE FILE NAME IS INCORRECT\033[0m")
		os.Exit(0)
	}
}
