package main

import (
	"fmt"
	"math"
)

var sizesquare = GetsQuare(tetris)
// var roted = 0
var solved = []onetetris{}

type onetetris struct {
	data   [][]rune
	width  int
	heigth int
}
var tetrist = Strucoftetrislist(tetris)

func Resolve(tetris [][]string) {
	var squaretetris = [][]rune{}
	var model = [][]rune{}
	r:=0
	for i := 0; i < sizesquare; i++ {
		tab := []rune{}
		for i := 0; i < sizesquare; i++ {
			tab = append(tab, '.')
		}
		model = append(model, tab)
	}
	squaretetris=PlaceThetetris(tetrist,model)
	// Printsquaretetris(squaretetris)
	// fmt.Println("")
	for r < len(tetrist) && len(tetrist) != len(solved) {
		rotateRight(tetrist,1)
		squaretetris=PlaceThetetris(tetrist,model)
		Printsquaretetris(squaretetris)
		// fmt.Println(len(solved))
		// fmt.Println(CountPoint(squaretetris))
	    fmt.Println(r)
		r++
	}
	for len(tetris) != len(solved) {
		model=Resizeboard(model)
		squaretetris=PlaceThetetris(tetrist,model)
	}
	Printsquaretetris(squaretetris)
	fmt.Println(CountPoint(squaretetris))
	fmt.Println("")
}

//get pposition of tetris
func GetPosition(tetris onetetris, x, y int, isvalide bool,squaretetris [][]rune) (int, int, bool) {

	for i := 0; i < tetris.heigth; i++ {
		for j := 0; j < tetris.width; j++ {
			if (tetris.data[i][j]=='.'){
				isvalide = true
			}else if y+tetris.heigth <= len(squaretetris) && x+tetris.width <= len(squaretetris) && (squaretetris[y+i][x+j] == '.' ) {
				isvalide = true
			} else {
				isvalide = false
				break
			}
		}
		if !isvalide {
			break
		}
	}
	if isvalide || y == sizesquare-1 {
		return x, y, isvalide
	}
	if !isvalide && x < sizesquare-1 {
		x++
	}
	if !isvalide && x == sizesquare-1 {
		y++
		x = 0
	}

	return GetPosition(tetris, x, y, isvalide,squaretetris)
}

//place one tetris in squarboard
func PlaceOnetetris(x, y int, ontetris onetetris,squaretetris [][]rune) {
	for i := 0; i < ontetris.heigth; i++ {
		for j := 0; j < ontetris.width; j++ {
			if ontetris.data[i][j]=='.'{
				continue
			}else{
				squaretetris[y+i][x+j] = ontetris.data[i][j]
			}
		}
	}
}

//place the tetris
func PlaceThetetris(tetris []onetetris,model [][]rune) [][]rune{
	squaretetris:=make([][]rune, len(model))
	Copyrunes(squaretetris,model)
	solved=[]onetetris{}
	roted:=0
	for i := 0; i < len(tetris); i++ {
		x, y := 0, 0
		is := false
		t, g, o := GetPosition(tetris[i], x, y, is,squaretetris)
		if o {
			PlaceOnetetris(t, g, tetris[i],squaretetris)
			solved = append(solved, tetris[i])
		} else if !o && roted < len(tetris)-1{
			Copyrunes(squaretetris,model)
			solved=[]onetetris{}
			rotateRight(tetris[1:],1)
			
			roted++
			i = -1
		}else if !o && roted > len(tetris)*2 -1{
			break
		}
	}
	return squaretetris
}

//get the size of square
func GetsQuare(tetris [][]string) int {
	v := int(math.Ceil(math.Sqrt(float64(len(tetris) * 4))))
	return v
}

func Strucoftetrislist(t [][]string) []onetetris {
	_tetriste := []onetetris{}
	for _, v := range t {
		_tetris := [][]rune{}
		for _, y := range v {
			tetri := []rune{}
			for _, k := range y {
				tetri = append(tetri, k)
			}
			_tetris = append(_tetris, tetri)
		}
		bb := onetetris{
			_tetris,
			len(_tetris[0]),
			len(_tetris),
		}
		_tetriste = append(_tetriste, bb)
	}
	return _tetriste
}

func Resizeboard(model [][]rune) [][]rune{
	for i := 0; i < len(model); i++ {
		model[i] = append(model[i], '.')
	}
	return append(model, model[0])
}

func Copyrunes(b,a [][]rune ){
	for i := range a {
		b[i] = make([]rune, len(a[i]))
		copy(b[i], a[i])
	}
}

func rotateRight(arr []onetetris, k int) {
    n := len(arr)
    k = k % n
    temp := make([]onetetris, k)
    copy(temp, arr[n-k:])
    copy(arr[k:], arr[:n-k])
    copy(arr, temp)
}