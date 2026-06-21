package cmd

import (
	"fmt"
	"strconv"
)

const emptyTile = '.'
const queenTile = 'Q'

func Solve(input string) [][]rune {
	n, err := strconv.Atoi(input)
	if err != nil || n <= 0 {
		fmt.Println("Invalid input. Please provide a positive integer for n.")
		return nil
	}

	// Construct an empty chessboard, each tile is empty (represented by ".")
	board := make([][]rune, n)
	for i := range board {
		board[i] = make([]rune, n)
		for j := range board[i] {
			board[i][j] = emptyTile
		}
	}

	if solveNQueens(board, 0) {
		return board
	}

	return nil
}

func solveNQueens(board [][]rune, row int) bool {
	if row >= len(board) {
		return true
	}

	for col := 0; col < len(board); col++ {
		if canAccommodateQueen(board, row, col) {
			// Place a queen at this location in the current row
			board[row][col] = queenTile

			// Attempt to place a queen in the next row
			if solveNQueens(board, row+1) {
				return true
			}

			// If placing a queen in the next row didn't lead to a solution, backtrack and remove the queen from this location
			board[row][col] = emptyTile
		}
	}

	return false
}

func canAccommodateQueen(board [][]rune, row, col int) bool {
	// Check the column for any existing queens
	for i := range row {
		if board[i][col] == queenTile {
			return false
		}
	}

	// Check the upper left diagonal for any existing queens
	for i, j := row, col; i >= 0 && j >= 0; i, j = i-1, j-1 {
		if board[i][j] == queenTile {
			return false
		}
	}

	// Check the upper right diagonal for any existing queens
	for i, j := row, col; i >= 0 && j < len(board); i, j = i-1, j+1 {
		if board[i][j] == queenTile {
			return false
		}
	}

	return true
}
