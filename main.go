package main

import (
	"fmt"
	"strings"
)

var tetris, err = GetTetris()

func main() {

	if err != "" {
		fmt.Println("\033[31mERROR\033[0m")
		return
	}
	printsquaretetris()
}

func printsquaretetris() {
	tt := []string{}
	for _, v := range Resolve(tetris) {
		s := ""
		for _, y := range v {
			s += string(y)
		}
		tt = append(tt, s)
	}

	fmt.Println(sizesquare)
	fmt.Println(strings.Join(tt, "\n"))
}

// error management
func Error(err error) {
	if err != nil {
		panic("ERROR")
	}
}
