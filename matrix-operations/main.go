package main

import "fmt"

func main() {
	matrix1 := [2][2]int{
		{4, 5},
		{1, 2},
	}

	matrix2 := [2][2]int{
		{6, 7},
		{3, 4},
	}

	result := add(matrix1, matrix2)
	fmt.Println(result)

	result = subtract(matrix1, matrix2)
	fmt.Println(result)

	result = multiply(matrix1, matrix2)
	fmt.Println(result)

	result = transpose(matrix1)
	fmt.Println(result)

	det := determinant(matrix1)
	fmt.Println(det)

	invMat := inverse(matrix1)
	fmt.Println(invMat)
}

func add(matrix1, matrix2 [2][2]int) [2][2]int {
	matrix := [2][2]int{}
	order := len(matrix1)

	for row := range order {
		for col := range order {
			matrix[row][col] = matrix1[row][col] + matrix2[row][col]
		}
	}

	return matrix
}

func subtract(matrix1, matrix2 [2][2]int) [2][2]int {
	matrix := [2][2]int{}
	order := len(matrix1)

	for row := range order {
		for col := range order {
			matrix[row][col] = matrix1[row][col] - matrix2[row][col]
		}
	}

	return matrix
}

func multiply(matrix1, matrix2 [2][2]int) [2][2]int {
	matrix := [2][2]int{}
	order := len(matrix1)

	for row := range order {
		for col := range order {
			matrixField := 0
			for n := range order {
				matrixField += matrix1[row][n] * matrix2[n][col]
			}

			matrix[row][col] = matrixField
		}
	}

	return matrix
}

func transpose(matrix [2][2]int) [2][2]int {
	transposedMat := [2][2]int{}
	order := len(matrix)

	for row := range order {
		for col := range order {
			transposedMat[row][col] = matrix[col][row]
		}
	}

	return transposedMat
}

func determinant(matrix [2][2]int) int {
	return (matrix[0][0] * matrix[1][1]) - (matrix[0][1] * matrix[1][0])
}

func inverse(matrix [2][2]int) [2][2]float64 {
	det := determinant(matrix)
	invMat := [2][2]float64{}
	order := len(invMat)

	if det == 0 {
		return invMat
	}

	// invMat[0][0] = float64(matrix[1][1]) / float64(det)
	// invMat[0][1] = -1 * float64(matrix[0][1]) / float64(det)
	// invMat[1][0] = -1 * float64(matrix[1][0]) / float64(det)
	// invMat[1][1] = float64(matrix[0][0]) / float64(det)

	for row := range order {
		for col := range order {
			if row != col {
				invMat[row][col] = -1 * float64(matrix[col][row]) / float64(det)
			} else {
				invMat[row][col] = float64(matrix[1-row][1-col]) / float64(det)
			}
		}
	}
	return invMat
}
