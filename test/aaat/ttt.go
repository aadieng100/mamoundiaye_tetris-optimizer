package main

import (
    "fmt"
)

type Piece struct {
    id    byte
    shape [][]byte
}

// Define all the pieces
var pieces = []Piece{
    {'A', [][]byte{
        {'#', '.', '.', '.'},
        {'#', '.', '.', '.'},
        {'#', '.', '.', '.'},
        {'#', '.', '.', '.'},
    }},
    {'B', [][]byte{
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'#', '#', '#', '#'},
    }},
    {'C', [][]byte{
        {'.', '#', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '.', '.'},
    }},
    {'D', [][]byte{
        {'.', '.', '#', '.'},
        {'.', '#', '#', '.'},
        {'.', '#', '.', '.'},
        {'.', '.', '.', '.'},
    }},
    {'E', [][]byte{
        {'#', '.', '.', '.'},
        {'#', '.', '.', '.'},
        {'#', '.', '.', '.'},
        {'#', '.', '.', '.'},
    }},
    {'F', [][]byte{
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'#', '#', '#', '#'},
    }},
    {'G', [][]byte{
        {'.', '#', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '.', '.'},
    }},
    {'H', [][]byte{
        {'.', '.', '#', '.'},
        {'.', '#', '#', '.'},
        {'.', '#', '.', '.'},
        {'.', '.', '.', '.'},
    }},  {'I', [][]byte{
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'#', '#', '#', '#'},
    }},
    {'J', [][]byte{
        {'.', '#', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '.', '.'},
    }},
    {'K', [][]byte{
        {'.', '.', '#', '.'},
        {'.', '#', '#', '.'},
        {'.', '#', '.', '.'},
        {'.', '.', '.', '.'},
    }},  {'L', [][]byte{
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'.', '.', '.', '.'},
        {'#', '#', '#', '#'},
    }},
    {'M', [][]byte{
        {'.', '#', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '#', '.'},
        {'.', '.', '.', '.'},
    }},
}

func printBoard(board [][]byte) {
    for i := 0; i < len(board); i++ {
        for j := 0; j < len(board[i]); j++ {
            fmt.Printf("%c", board[i][j])
        }
        fmt.Println()
    }
    fmt.Println()
}

func canPlace(board [][]byte, piece Piece, x, y int) bool {
    for i := 0; i < len(piece.shape); i++ {
        for j := 0; j < len(piece.shape[i]); j++ {
            if piece.shape[i][j] == '#' {
                if x+i >= len(board) || y+j >= len(board[i]) {
                    return false
                }
                if board[x+i][y+j] != '.' {
                    return false
                }
            }
        }
    }
    return true
}

func placePiece(board [][]byte, piece Piece, x, y int) {
    for i := 0; i < len(piece.shape); i++ {
        for j := 0; j < len(piece.shape[i]); j++ {
            if piece.shape[i][j] == '#' {
                board[x+i][y+j] = piece.id
            }
        }
    }
}

func removePiece(board [][]byte, piece Piece, x, y int) {
    for i := 0; i < len(piece.shape); i++ {
        for j := 0; j < len(piece.shape[i]); j++ {
            if piece.shape[i][j] != '.' {
                board[x+i][y+j] = '.'
            }
        }
    }
}

func solve(board [][]byte, pieces []Piece, idx int) bool {
    if idx == len(pieces) {
        printBoard(board)
        return true
    }

    for i := 0; i < len(board); i++ {
        for j := 0; j < len(board[i]); j++ {
            if canPlace(board, pieces[idx], i, j) {
                placePiece(board, pieces[idx], i, j)
                if solve(board, pieces, idx+1) {
                    return true
                }
                removePiece(board, pieces[idx], i, j)
            }
        }
    }

    return false
}

func main() {
    // Create the board
    model := [][]byte{}
	for i := 0; i < 8; i++ {
		tab := []byte{}
		for i := 0; i < 6; i++ {
			tab = append(tab, '.')
		}
		model = append(model, tab)
	}

    // Solve the problem using backtracking
    solve(model, pieces, 0)
}
