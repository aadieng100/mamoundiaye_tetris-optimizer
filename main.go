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
	// bap := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m"}
	// b := 0
	// for b < len(bap) {
	// 	a := 0
	// 	bap=rotateRights(bap, 1)
	// 	for a < len(bap)-1 {
	// 		tab:=append(bap[:1],rotateRights(bap[1:], 1)...)
	// 		fmt.Println(tab)
	// 		a++
	// 	}
	// 	fmt.Println(bap)
	// 	b++
	// }
	
	// alltetrisp:=[][]onetetris{}
	// alltetrisp=permutetetris(tetrist)
	// fmt.Println(alltetrisp)
	TransformToAlpha(tetris)
	writetetris(tetris)
}

func rotateRights(arr []string, k int) []string {
	n := len(arr)
	k = k % n
	temp := make([]string, k)
	copy(temp, arr[n-k:])
	copy(arr[k:], arr[:n-k])
	copy(arr, temp)
	return arr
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
	err := ioutil.WriteFile("alphatetris.txt", towrite, 0777)
	Error(err)
}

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

// error management
func Error(err error) {
	if err != nil {
		fmt.Println("ERROR")
		os.Exit(0)
	}
}
