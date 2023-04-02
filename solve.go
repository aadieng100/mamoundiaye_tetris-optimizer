package main

import (
	"math"
)

// var roted = 0
// var solved = []onetetris{}

type onetetris struct {
	data   [][]rune
	width  int
	heigth int
}


//********************MAIN FONCTION FOR RESOLVE TETRIS *************************
func Resolve(tetris [][]string) [][]rune {
	var tetrist = Strucoftetrislist(tetris)
	sizesquare := GetsQuare(tetris)
	squaretetris := Makesqare(sizesquare)
	for !solve(squaretetris, tetrist, 0) {
		sizesquare = sizesquare + 1
		squaretetris = Makesqare(sizesquare)
	}
	return squaretetris
}

//*************************GET POSITION OF TETRIS****************************
func ISPosition(squaretetris [][]rune, tetris onetetris, y, x int) bool {

	for i := 0; i < tetris.heigth; i++ {
		for j := 0; j < tetris.width; j++ {
			if tetris.data[i][j] != '.' {
				if y+tetris.heigth > len(squaretetris) || x+tetris.width > len(squaretetris) {
					return false
				}
				if squaretetris[y+i][x+j] != '.' {
					return false
				}
			}
		}
	}
	return true
}

//********************PLACE ONE TETRIS IN SQUARBOARD ********************
func PlaceOnetetris(squaretetris [][]rune, ontetris onetetris, y, x int) {
	for i := 0; i < ontetris.heigth; i++ {
		for j := 0; j < ontetris.width; j++ {
			if ontetris.data[i][j] == '.' {
				continue
			} else {
				squaretetris[y+i][x+j] = ontetris.data[i][j]
			}
		}
	}
}

//************************REMOVE THE TETRIS POSITION*****************
func RemoveTetris(board [][]rune, piece onetetris, y, x int) {
	for i := 0; i < piece.heigth; i++ {
		for j := 0; j < piece.width; j++ {
			if piece.data[i][j] != '.' {
				board[y+i][x+j] = '.'
			}
		}
	}
}

//**************************THE MAIN FUNCTION FOR PLACE THE TITRIS****************
func solve(squaretetris [][]rune, pieces []onetetris, idx int) bool {
	if idx == len(pieces) {
		return true
	}

	for i := 0; i < len(squaretetris); i++ {
		for j := 0; j < len(squaretetris[i]); j++ {
			if ISPosition(squaretetris, pieces[idx], i, j) {
				PlaceOnetetris(squaretetris, pieces[idx], i, j)
				if solve(squaretetris, pieces, idx+1) {
					return true
				}
				RemoveTetris(squaretetris, pieces[idx], i, j)
			}
		}
	}

	return false
}

//*********************MAKE THE  SQUARE BAORD WITH A SIZE**************************
func Makesqare(sizesquare int) [][]rune {
	m := [][]rune{}
	for i := 0; i < sizesquare; i++ {
		tab := []rune{}
		for i := 0; i < sizesquare; i++ {
			tab = append(tab, '.')
		}
		m = append(m, tab)
	}
	return m
}

//****************** GET THE SIZE *********************************
func GetsQuare(tetris [][]string) int {
	v := int(math.Ceil(math.Sqrt(float64(len(tetris) * 4))))
	return v
}

//**********************TRANSFORME ALL THE TETRIS IN STRUCT LIST****************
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

//******************RISIZE THE SQUARE *******************
func Resizeboard(model [][]rune) [][]rune {
	for i := 0; i < len(model); i++ {
		model[i] = append(model[i], '.')
	}
	return append(model, model[0])
}
