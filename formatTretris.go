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
		var listTetris []string
		if len(strings.Split(tetris, "\n")) == 4 {
			listTetris=append(listTetris, tetris)
		} else { 
			listTetris=strings.Split(tetris,"\n\n")
		}
		var newlistTetris [][]string
		for _, v := range listTetris {
			newlistTetris=append(newlistTetris, strings.Split(v,"\n"))
		}
		if IsValide(newlistTetris){
			fmt.Println("goood")
		}else{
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
func IsValide(s [][]string) bool {
	is_tetris:=false
	for _, v := range s {
		if len(v)==4 {
			for _, j := range v {
				if len(j)==4 {
					is_tetris=true
				}else{
					return false
				}
			}
		}else {
			return false
		}
	}
 return is_tetris
}
//verif if domino are linked

func IslinkedDomino(){

}
// //parse tetris
// func Parse(){
// }

