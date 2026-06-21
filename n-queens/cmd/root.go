package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "n-queens",
	Short: "A backtracking algorithm to solve the N-Queens problem",
	Long:  "The N-Queens problem is a classic backtracking problem that involves placing N queens on an N x N chessboard such that no two queens threaten each other. This means that no two queens can be in the same row, column, or diagonal.",
	Run: func(cmd *cobra.Command, args []string) {
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "An error occurred while executing N-Queens '%s\n", err)
		os.Exit(1)
	}
}
