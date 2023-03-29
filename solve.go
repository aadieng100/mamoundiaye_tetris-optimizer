package main

import (
	"math"
)

var sizesquare = GetsQuare(tetris)
var squaretetris = [][]rune{}
var model = [][]rune{}
var roted = 0
var solved = []onetetris{}

type onetetris struct {
	data   [][]rune
	width  int
	heigth int
}
var tetrist = Strucoftetrislist(tetris)

func Resolve(tetris [][]string) {

	for i := 0; i < sizesquare; i++ {
		tab := []rune{}
		for i := 0; i < sizesquare; i++ {
			tab = append(tab, '.')
		}
		model = append(model, tab)
	}
	PlaceThetetris(tetrist)
	Printsquaretetris()
}

//get pposition of tetris
func GetPosition(tetris onetetris, x, y int, isvalide bool) (int, int, bool) {

	for i := 0; i < tetris.heigth; i++ {
		for j := 0; j < tetris.width; j++ {
			if y+tetris.heigth <= sizesquare && x+tetris.width <= sizesquare && (squaretetris[y+i][x+j] == '.') {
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

	return GetPosition(tetris, x, y, isvalide)
}

//place one tetris in squarboard
func PlaceOnetetris(x, y int, ontetris onetetris) {
	for i := 0; i < ontetris.heigth; i++ {
		for j := 0; j < ontetris.width; j++ {
			squaretetris[y+i][x+j] = ontetris.data[i][j]
		}
	}
}

//place the tetris
func PlaceThetetris(tetris []onetetris) {
	squaretetris=model
	for i := 0; i < len(tetris); i++ {
		x, y := 0, 0
		is := false
		t, g, o := GetPosition(tetris[i], x, y, is)
		if o {
			PlaceOnetetris(t, g, tetris[i])
			solved = append(solved, tetris[i])
		} else if roted < len(tetris)-1 {
			squaretetris=model
			solved=[]onetetris{}
			roted++
			i = -1
		}
	}
	for len(tetris) != len(solved) {
		Resizeboard()
		PlaceThetetris(tetris)
	}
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

func Resizeboard(){
	for i := 0; i < len(model); i++ {
		model[i] = append(model[i], '.')
	}
	model=append(model, model[0])
}