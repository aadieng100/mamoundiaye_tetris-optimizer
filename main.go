package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

var tetris, err = GetTetris()

func main() {

	if err != "" {
		fmt.Println("\033[31mERROR\033[0m")
		return
	}
	Resolve(tetris)
	TransformToAlpha(tetris)
	writetetris(tetris)
}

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
	// fmt.Println(Resolve(tetris))
}
func writetetris(tetris [][]string) {
	s := []string{}
	for _, v := range tetris {
		s = append(s, strings.Join(v, "\n"))
	}
	towrite := []byte(strings.Join(s, "\n\n"))
	err:= ioutil.WriteFile("alphatetris.txt", towrite, 0777)
	Error(err)
}

func CountPoint( t [][]rune) int{
	i:=0
	for _, v := range t {
		for _, y := range v {
			if y=='.' {
				i++
			}
		}
	}
	return i
}

// error management
func Error(err error) {
	if err != nil {
		fmt.Println("ERROR")
		os.Exit(0)
	}
}
