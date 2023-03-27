package main

import "math"

var sizesquare = GetsQuare(tetris)
var squaretetris = [][]rune{}

type onetetris struct {
	data   [][]rune
	width  int
	heigth int
}

func Resolve(tetris [][]string) [][]rune {

	for i := 0; i < sizesquare; i++ {
		tab := []rune{}
		for i := 0; i < sizesquare; i++ {
			tab = append(tab, '.')
		}
		squaretetris = append(squaretetris, tab)
	}
	// for _, v := range tetris {
	// 	PlaceThetetris(v)
	// }
	return squaretetris
}
//place the tetris
func PlaceThetetris(onetetris []string) {
	j := 0
	for i := 0; i < len(onetetris); i++ {

		j++
	}
}

//get the size of square
func GetsQuare(tetris [][]string) int {
	v := int(math.Ceil(math.Sqrt(float64(len(tetris) * 4))))
	if v >= 4 {
		return v
	}
	return 4
}

func strucoftetrislist(t [][]string) []onetetris {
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
