package cmd

import (
	"fmt"
	"os"

	svg "github.com/ajstarks/svgo"
	"github.com/spf13/cobra"
)

const (
	squareSize = 64
	padding    = 24
	lightFill  = "#f0d9b5"
	darkFill   = "#b58863"
	boardBg    = "#f7f3e8"
	queenFill  = "#1f1f1f"
)

var solveCmd = &cobra.Command{
	Use:   "solve [n]",
	Short: "Solve the N-Queens problem for a given n",
	Long:  "This command solves the N-Queens problem for a given n, where n is the size of the chessboard and the number of queens to place.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		solution := Solve(args[0])
		if solution == nil {
			fmt.Println("No solution found or an error occurred.")
			return
		}

		if err := writeSVG(fmt.Sprintf("solution_%s.svg", args[0]), solution); err != nil {
			fmt.Println("Failed to write SVG:", err)
			return
		}

		fmt.Println("Solution found! Wrote solution to", fmt.Sprintf("solution_%s.svg", args[0]))
	},
}

func writeSVG(filename string, board [][]rune) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	size := len(board)
	canvasSize := size*squareSize + padding*2

	canvas := svg.New(file)
	canvas.Start(canvasSize, canvasSize)
	canvas.Rect(0, 0, canvasSize, canvasSize, "fill:"+boardBg)

	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			x := padding + col*squareSize
			y := padding + row*squareSize

			var fill string
			if size%2 == 0 {
				fill = lightFill
			} else {
				fill = darkFill
			}
			if (row+col)%2 == 1 {
				if size%2 == 0 {
					fill = darkFill
				} else {
					fill = lightFill
				}
			}

			canvas.Rect(x, y, squareSize, squareSize, "fill:"+fill)

			if board[row][col] == queenTile {
				cx := x + squareSize/2
				cy := y + squareSize/2 + squareSize/6
				canvas.Text(cx, cy, "♛", "text-anchor:middle;font-size:42px;font-family:serif;fill:"+queenFill)
			}
		}
	}

	canvas.End()
	return nil
}

func init() {
	rootCmd.AddCommand(solveCmd)
}
