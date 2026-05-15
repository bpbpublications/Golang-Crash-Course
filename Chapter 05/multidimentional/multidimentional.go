package main

import "fmt"

func main() {
	matrix := [2][2]int{
		{1, 2},
		{3, 4},
	}

	matrix[0][1] = 99
	fmt.Println(matrix) // Output: [[1 99] [3 4]]

	matrixV1 := [3][4]int{}
	fmt.Println("Rows:", len(matrixV1))       // Output: 3
	fmt.Println("Columns:", len(matrixV1[0])) // Output: 4

	grid := [][]int{
		{1, 2, 3},
		{4, 5},
		{6},
	}
	fmt.Println(grid) // Output: [[1 2 3] [4 5] [6]]

	rows := 3
	cols := 4
	gridV1 := make([][]int, rows)
	for i := range gridV1 {
		gridV1[i] = make([]int, cols)
	}
	fmt.Println(gridV1) // Output: [[0 0 0 0] [0 0 0 0] [0 0 0 0]]

	gridV2 := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(gridV2[1][2]) // Output: 6
	gridV2[1][2] = 99
	fmt.Println(gridV2) // Output: [[1 2 3] [4 5 99]]

	gridV3 := [][]int{
		{1, 2},
		{3, 4},
	}
	newRow := []int{5, 6}
	gridV3 = append(gridV3, newRow)
	fmt.Println(gridV3) // Output: [[1 2] [3 4] [5 6]]

	gridV4 := [][]int{
		{1, 2},
		{3, 4},
		{5, 6},
	}
	gridV4 = append(gridV4[:1], gridV4[2:]...)
	fmt.Println(gridV4) // Output: [[1 2] [5 6]]

	matrix1 := [2][2]int{{1, 2}, {3, 4}}
	matrix2 := [2][2]int{{5, 6}, {7, 8}}
	result := matrixAddition(matrix1, matrix2)
	fmt.Println(result) // Output: [[6 8] [10 12]]

	gridV5 := createGrid(3, 3)
	gridV5[1][1] = 9
	fmt.Println(gridV5) // Output: [[0 0 0] [0 9 0] [0 0 0]]

}

func matrixAddition(a, b [2][2]int) [2][2]int {
	var result [2][2]int
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			result[i][j] = a[i][j] + b[i][j]
		}
	}
	return result
}

func createGrid(rows, cols int) [][]int {
	grid := make([][]int, rows)
	for i := range grid {
		grid[i] = make([]int, cols)
	}
	return grid
}
