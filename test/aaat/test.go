package main

import (
	"bufio"
	"fmt"
	"os"
)

// Define the tetromino shapes
var tetrominoes = map[rune][]string{
	'A': {"...#", "...#", "...#", "...#"},
	'B': {"####"},
	'C': {".###", "...#", "...."},
	'D': {"....", "..##", ".##.", "...."},
}

func principal() {
	// Read the tetrominoes list from the input file
	file, err := os.Open("tetrominoes.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var tetrominoList []rune
	for scanner.Scan() {
		tetrominoList = append(tetrominoList, rune(scanner.Text()[0]))
	}

	// Calculate the minimum square size required to accommodate all tetrominoes
	numTetrominoes := len(tetrominoList)
	minSquareSize := numTetrominoes * 4

	// Initialize the square grid with dots
	square := make([][]rune, minSquareSize)
	for i := range square {
		square[i] = make([]rune, minSquareSize)
		for j := range square[i] {
			square[i][j] = '.'
		}
	}

	// Find the smallest square possible using backtracking
	square =nil

	// Print the resulting square grid with the placed tetrominoes
	for _, row := range square {
		fmt.Println(string(row))
	}
}

// backtrack recursively tries to place the remaining tetrominoes in the square grid
// func backtrack(square [][]rune, tetrominoList []rune, index int) [][]rune {
// 	if index == len(tetrominoList) {
// 		return square
// 	}
// 	tetromino := tetrominoes[tetrominoList[index]]

// 	// Try to place the tetromino in every possible position in the square
// 	for x := 0; x <= len(square)-len(tetromino[0]); x++ {
// 		for y := 0; y <= len(square)-len(tetromino); y++ {
// 			if canPlace(square, tetromino, x, y) {
// 				newSquare := place(square, tetromino, x, y)
// 				result := backtrack(newSquare, tetrominoList, index+1)
// 				if result != nil {
// 					return result
// 				}
// 			}
// 		}
// 	}
// 	return nil
// }

// // canPlace checks if the tetromino can be placed at the given position in the square
// func place(square [][]rune, tetromino []string, x, y int) bool {
// 	for i := 0; i < len(tetromino); i++ {
// 		for j := 0; j < len(tetromino[0]); j++ {
// 			if tetromino[i][j] == '#' && square[y+i][x+j] != '.' {
// 				return false
// 			}
// 		}
// 	}
// 	return true
// }

// // place returns a new square with the tetromino placed at the given position
// func placePiece(board [][]rune, piece string, x, y int) {
//     for i := 0; i < len(piece); i++ {
//         for j := 0; j < len(piece[i]); j++ {
//             if piece[i][j] == '#' {
//                 board[x+i][y+j] = piece.id
//             }
//         }
//     }
// }
