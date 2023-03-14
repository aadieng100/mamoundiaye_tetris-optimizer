package main

import (
	"fmt"
	"strings"
)

func main() {
	tetris, err :=GetTetris()
	if err != "" {
		fmt.Println("ERROR")
		return 
	}
	tt:=[]string{}
	for _, v := range tetris {
		tt = append(tt, strings.Join(v,"\n"))
	}
	fmt.Println(strings.Join(tt,"\n\n"))
}

// error management
func Error(err error) {
	if err != nil {
		panic("ERROR")
	}
}

func ErrorStr(err string) {
	if err != "" {
		panic("ERROR")
	}
}
