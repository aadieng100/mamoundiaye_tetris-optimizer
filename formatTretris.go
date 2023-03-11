package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

// get all tetris in file
func GetTetris() {
	args := os.Args[1:]
	file := args[0]

	data, err := ioutil.ReadFile(file)
	Error(err)
	tetris := string(data)
	if len(strings.Split(tetris, "\n")) >= 4 {
		if len(strings.Split(tetris, "\n")) == 4 {
			fmt.Println("good")
		} else {
			fmt.Println("ERROR")
		}
	} else {
		fmt.Println("ERROR")
	}
}

// error management
func Error(err error) {
	if err != nil {
		fmt.Println("ERROR")
	}
}

// verif if we vahe good tetris
func Verif(s string) bool {
 return true
}

//parse tetris

