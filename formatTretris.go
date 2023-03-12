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
		if !IslinkedDomino(v){
			return false
		}
	}
 return is_tetris
}

//verif if domino are linked
func IslinkedDomino( s []string) bool{
	isLinked:=false
	linkednum:=false
	domino:=0
	for j, v := range s {
		for i := 0; i < len(v); i++ {
			if v[i]=='#'{
				if (i + 1<len(v)-1 && v[i+1]=='#') || (i > 0 && v[i-1]=='#') || (j > 0 && s[j-1][i]=='#') || (j <len(s)-1 && s[j+1][i]=='#') {
					linkednum=true
				}else{
					return false
				}
				// if i > 0 && v[i-1]=='#'{
				// 	linkednum+=1
				// }
				// if j > 0 && s[j-1][i]=='#'{
				// 	linkednum+=1
				// }
				// if j <len(s)-1 && s[j+1][i]=='#'{
				// 	linkednum+=1
				// }
				domino+=1
			}
		}
	}
	if linkednum && domino==4{
		isLinked=true
	}
return isLinked
}
// //parse tetris
// func Parse(){
// }

