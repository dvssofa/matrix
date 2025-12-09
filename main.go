package main

import "fmt"

func addMatrices(a, b [][]float64) ([][]float64, error) {
	if len(a) != len(b) || len(a[0]) != len(b[0]) {
		return nil, fmt.Errorf("матрицы должны быть одного размера")
	}

	rows := len(a)
	cols := len(a[0])
	res := make([][]float64, rows)

	for i := 0; i < rows; i++ {
		res[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			res[i][j] = a[i][j] + b[i][j]
		}
	}
	return res, nil
}

func multiplyByScalar(a [][]float64, scalar float64) [][]float64 {
	rows := len(a)
	cols := len(a[0])
	res := make([][]float64, rows)

	for i := 0; i < rows; i++ {
		res[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			res[i][j] = a[i][j] * scalar
		}
	}
	return res
}

func multiplyMatrices(a, b [][]float64) ([][]float64, error) {
	if len(a[0]) != len(b) {
		return nil, fmt.Errorf("число столбцов первой матрицы должно равняться числу строк второй")
	}

	rows := len(a)
	cols := len(b[0])
	n := len(a[0])
	res := make([][]float64, rows)

	for i := 0; i < rows; i++ {
		res[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			sum := 0.0
			for k := 0; k < n; k++ {
				sum += a[i][k] * b[k][j]
			}
			res[i][j] = sum
		}
	}
	return res, nil
}

func createMatrix(rows, cols int) [][]float64 {
	matrix := make([][]float64, rows)
	for i := range matrix {
		matrix[i] = make([]float64, cols)
	}
	return matrix
}

func printMatrix(m [][]float64) {
	for i := 0; i < len(m); i++ {
		for j := 0; j < len(m[0]); j++ {
			fmt.Printf("%8.2f", m[i][j])
		}
		fmt.Println()
	}
}

func inputMatrix(rows, cols int) [][]float64 {
	matrix := createMatrix(rows, cols)
	fmt.Printf("Введите матрицу %dx%d:\n", rows, cols)
	for i := 0; i < rows; i++ {
		fmt.Printf("Строка %d: ", i+1)
		for j := 0; j < cols; j++ {
			fmt.Scan(&matrix[i][j])
		}
	}
	return matrix
}

func showMenu() int {
	var choice int
	fmt.Println("\n=== КАЛЬКУЛЯТОР МАТРИЦ ===")
	fmt.Println("1. Сложение матриц")
	fmt.Println("2. Умножение матрицы на число")
	fmt.Println("3. Умножение матриц")
	fmt.Println("4. Примеры работы")
	fmt.Println("5. Выход")
	fmt.Print("Выберите операцию: ")
	fmt.Scan(&choice)
	return choice
}

func showExamples() {
	fmt.Println("\n=== ПРИМЕРЫ РАБОТЫ ===")

	fmt.Println("\n1. Сложение матриц 2x2:")
	mat1 := [][]float64{{1, 2}, {3, 4}}
	mat2 := [][]float64{{5, 6}, {7, 8}}
	fmt.Println("Матрица A:")
	printMatrix(mat1)
	fmt.Println("Матрица B:")
	printMatrix(mat2)

	result, err := addMatrices(mat1, mat2)
	if err == nil {
		fmt.Println("Результат A + B:")
		printMatrix(result)
	}

	fmt.Println("\n2. Умножение матрицы на число (2.5):")
	result2 := multiplyByScalar(mat1, 2.5)
	printMatrix(result2)

	fmt.Println("\n3. Умножение матриц 3x3:")
	mat3 := [][]float64{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	mat4 := [][]float64{{9, 8, 7}, {6, 5, 4}, {3, 2, 1}}
	fmt.Println("Матрица C:")
	printMatrix(mat3)
	fmt.Println("Матрица D:")
	printMatrix(mat4)

	result3, err := multiplyMatrices(mat3, mat4)
	if err == nil {
		fmt.Println("Результат C × D:")
		printMatrix(result3)
	}
}

func main() {
	for {
		choice := showMenu()

		switch choice {
		case 1:
			var rows, cols int
			fmt.Print("Введите размеры матриц (строки столбцы): ")
			fmt.Scan(&rows, &cols)

			fmt.Println("Первая матрица:")
			mat1 := inputMatrix(rows, cols)

			fmt.Println("Вторая матрица:")
			mat2 := inputMatrix(rows, cols)

			result, err := addMatrices(mat1, mat2)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Результат сложения:")
				printMatrix(result)
			}

		case 2:
			var rows, cols int
			var scalar float64
			fmt.Print("Введите размеры матрицы (строки столбцы): ")
			fmt.Scan(&rows, &cols)
			fmt.Print("Введите число для умножения: ")
			fmt.Scan(&scalar)

			matrix := inputMatrix(rows, cols)
			result := multiplyByScalar(matrix, scalar)

			fmt.Printf("Результат умножения на %.2f:\n", scalar)
			printMatrix(result)

		case 3:
			var rows1, cols1, rows2, cols2 int
			fmt.Print("Введите размеры первой матрицы (строки столбцы): ")
			fmt.Scan(&rows1, &cols1)
			fmt.Print("Введите размеры второй матрицы (строки столбцы): ")
			fmt.Scan(&rows2, &cols2)

			if cols1 != rows2 {
				fmt.Println("Ошибка: число столбцов первой матрицы должно равняться числу строк второй")
				continue
			}

			fmt.Println("Первая матрица:")
			mat1 := inputMatrix(rows1, cols1)
			fmt.Println("Вторая матрица:")
			mat2 := inputMatrix(rows2, cols2)

			result, err := multiplyMatrices(mat1, mat2)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Результат умножения:")
				printMatrix(result)
			}

		case 4:
			showExamples()

		case 5:
			fmt.Println("Выход из программы...")
			return

		default:
			fmt.Println("Неверный выбор, попробуйте снова")
		}
	}
}
