package main

import (
	"fmt"
	"os"
	"square-finder/matrixIO"
	"square-finder/squareFinder"
)

const (
	treeObject = '#'
)

func main() {
	treeMap, err := matrixIO.ParseMatrixInput(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	squaresCount, err := squareFinder.CountMatrixSquares(treeMap, treeObject)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println(squaresCount)
}
