package squareFinder

// checks 2 parallel characters to
// characters in [row1][column+step] and [row2][column+step] if they're equal targetChar
func isSquare(matrix [][]byte, targetChar byte, row1, row2, col, step int) bool {
	if col+step >= len(matrix[row1]) {
		return false
	}

	return matrix[row1][col+step] == targetChar && matrix[row2][col+step] == targetChar
}

// seeks for target character in specific column from specified starting point and returns their index
func seekForTargetInColumn(matrix [][]byte, targetChar byte, column int, start int) (int, bool) {
	var i int = start
	for {
		if i >= len(matrix) {
			break
		}
		if matrix[i][column] == targetChar {
			return i, true
		}
		i++
	}
	return 0, false
}

// Counts squares that can be formed with the target characters from specific row
func countForSquaresInRow(matrix [][]byte, targetChar byte, row int) (squaresCount int, err error) {
	for i := 0; i < len(matrix[row]); i++ {
		if matrix[row][i] == targetChar {
			var foundPos int
			var found bool
			prevFoundPos := row
			for {
				foundPos, found = seekForTargetInColumn(matrix, targetChar, i, prevFoundPos+1)
				if found == false {
					break
				}

				length := foundPos - row // squares must have the same length of all their sides
				if isSquare(matrix, targetChar, row, foundPos, i, length) {
					squaresCount++
				}
				prevFoundPos = foundPos
			}
		}
	}
	return squaresCount, nil
}

func CountMatrixSquares(matrix [][]byte, targetChar byte) (squaresCount int, err error) {
	if matrix == nil {
		return 0, nil
	}

	for i := range matrix {
		var rowSquaresCount int
		rowSquaresCount, err = countForSquaresInRow(matrix, targetChar, i)
		if err != nil {
			return 0, err
		}
		squaresCount += rowSquaresCount
	}
	return
}
