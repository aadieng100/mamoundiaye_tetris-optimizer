package main

import (
	"fmt"
	"strings"
)

var tetris, err = GetTetris()

func main() {
	
	if err != "" {
		fmt.Println("ERROR")
		return 
	}
	tt:=[]string{}
	for _, v := range tetris {
		tt = append(tt, strings.Join(v,"\n"))
	}
	// aaaa:="alpapie"
	// fmt.Println(aaaa[:2]+aaaa[3:])
	fmt.Println(strings.Join(tt,"\n\n"))
	fmt.Println(Resolve())
}

// error management
func Error(err error) {
	if err != nil {
		panic("ERROR")
	}
}
