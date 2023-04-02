package main

import (
	"fmt"
	"math"
)


// var roted = 0
// var solved = []onetetris{}

type onetetris struct {
	data   [][]rune
	width  int
	heigth int
}

var tetrist = Strucoftetrislist(tetris)
var model = [][]rune{}

//********************MAIN FONCTION FOR RESOLVE TETRIS *************************
func Resolve(tetris [][]string) {
	sizesquare := GetsQuare(tetris)
	i:=0
	squaretetris:=Makesqare(sizesquare)
	for !solve(squaretetris,tetrist,0) {
		sizesquare=sizesquare+1
		squaretetris=Makesqare(sizesquare)
		i++
	}
	Printsquaretetris(squaretetris)
	fmt.Println(CountPoint(squaretetris))
	fmt.Println("")
}

//*************************GET POSITION OF TETRIS****************************
func ISPosition(squaretetris [][]rune, tetris onetetris, y, x int ) bool {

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
		// Printsquaretetris(squaretetris)
		return true
	}

	for i := 0; i < len(squaretetris); i++ {
		for j := 0; j < len(squaretetris[i]); j++ {
			if ISPosition(squaretetris, pieces[idx], i, j) {
				PlaceOnetetris(squaretetris, pieces[idx], i, j)
				if solve(squaretetris, pieces, idx+1) {
					return true
				}
				Printsquaretetris(squaretetris)
				RemoveTetris(squaretetris, pieces[idx], i, j)
			}
		}
	}

	return false
}

//*********************MAKE THE  SQUARE BAORD WITH A SIZE**************************
func Makesqare(sizesquare int) [][]rune{
	m:=[][]rune{}
	for i := 0; i < sizesquare; i++ {
		tab := []rune{}
		for i := 0; i < sizesquare; i++ {
			tab = append(tab, '.')
		}
		m = append(m, tab)
	}
	return m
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

func Resizeboard(model [][]rune) [][]rune {
	for i := 0; i < len(model); i++ {
		model[i] = append(model[i], '.')
	}
	return append(model, model[0])
}

func Copyrunes(b, a [][]rune) {
	for i := range a {
		b[i] = make([]rune, len(a[i]))
		copy(b[i], a[i])
	}
}

func rotateRight(arr []onetetris, k int) []onetetris {
	n := len(arr)
	k = k % n
	temp := make([]onetetris, k)
	copy(temp, arr[n-k:])
	copy(arr[k:], arr[:n-k])
	copy(arr, temp)
	return arr
}
