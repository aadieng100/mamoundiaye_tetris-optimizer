package main

import (
	"io/ioutil"
	"os"
	"strings"
)

// get all tetris in file
func GetTetris() ([][]string, string) {
	newlistTetris := [][]string{}
	if len(os.Args)==2{

		args := os.Args[1:]
		file := args[0]
	
		data, err := ioutil.ReadFile(file)
		Error(err)
	
		tetris := string(data)
		if tetris[len(tetris)-1] == '\n' {
			tetris = tetris[:len(tetris)-1]
		}
		if len(strings.Split(tetris, "\n")) >= 4 {
			var listTetris []string
			if len(strings.Split(tetris, "\n")) == 4 {
				listTetris = append(listTetris, tetris)
			} else {
				listTetris = strings.Split(tetris, "\n\n")
			}
			for _, v := range listTetris {
				newlistTetris = append(newlistTetris, strings.Split(v, "\n"))
			}
			if IsValide(newlistTetris) {
				newlistTetris = Formatex(newlistTetris)
				for _, v := range newlistTetris {
					Formatey(v)
				}
				TransformToAlpha(newlistTetris)
				
				return newlistTetris, ""
			} else {
				return newlistTetris, "ERROR"
			}
		} else {
			return newlistTetris, "ERROR"
		}
	}else{
		return newlistTetris,"ERROR"
	}
}

// verif if we vahe good tetris
func IsValide(s [][]string) bool {
	is_tetris := false
	for _, v := range s {
		if len(v) == 4 {
			for _, j := range v {
				if len(j) == 4 {
					is_tetris = true
				} else {
					return false
				}
			}
		} else {
			return false
		}
		if !IslinkedDomino(v) {
			return false
		}
	}
	return is_tetris
}

// verif if domino are linked
func IslinkedDomino(s []string) bool {
	isLinked := false
	linkednum := 0
	domino := 0
	for j, v := range s {
		for i := 0; i < len(v); i++ {
			if v[i] != '.' && v[i] != '#' {
				return false
			}
			if v[i] == '#' {
				if i+1 <= 3 && v[i+1] == '#' {
					linkednum += 1
				}
				if i > 0 && v[i-1] == '#' {
					linkednum += 1
				}
				if j > 0 && s[j-1][i] == '#' {
					linkednum += 1
				}
				if j+1 <= 3 && s[j+1][i] == '#' {
					linkednum += 1
				}
				domino += 1
			}
		}
	}
	if (linkednum == 6 || linkednum == 8) && domino == 4 {
		isLinked = true
	}
	return isLinked
}

// parse tetris
func Formatex(s [][]string) [][]string {
	_s := [][]string{}
	for _, v := range s {
		_tetris := []string{}
		for _, j := range v {
			if strings.Contains(j, "#") {
				_tetris = append(_tetris, j)
			}
		}
		_s = append(_s, _tetris)
	}

	return _s
}

// delete verticale space
func Formatey(s []string) {
	line := s[0]
	nbry := 0
	for i, v := range line {
		if v == '.' {
			if Verify(s, i-nbry) {
				DeletePoint(s, i-nbry)
				nbry += 1
			}
		}
	}

}

// verif if ze have . in y tetris
func Verify(t []string, j int) bool {
	is := false
	for _, v := range t {
		for i := 0; i < len(v); i++ {
			if j == i {
				if v[i] == '.' {
					is = true
				} else {
					return false
				}
			}
		}
	}
	return is
}

// delete .
func DeletePoint(t []string, i int) {
	for j := 0; j < len(t); j++ {
		if i == 0 {
			t[j] = t[j][i+1:]
		} else {
			t[j] = t[j][:i] + t[j][i+1:]
		}
	}
}

func TransformToAlpha(t [][]string){
	alphabet := []rune("ABCDEFGHIJKLMNOPKRSTUVWXYZ")
	for i, v := range t {
		for j := 0; j < len(v); j++ {
			if i < 26 {
				v[j]=strings.ReplaceAll(v[j],"#",string(alphabet[i]))
			}
		}
	}
}
