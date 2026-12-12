package matrixIO

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

func ParseMatrixInput(input io.Reader) (matrix [][]byte, err error) {
	scanner := bufio.NewReader(input)

	for {
		var matrixElement []byte
		_, err = fmt.Fscanln(scanner, &matrixElement)

		if err != nil {
			if errors.Is(err, io.EOF) {
				return matrix, nil
			}

			return nil, err
		}

		matrix = append(matrix, matrixElement)
	}
}
