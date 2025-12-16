package main

import "fmt"

func main() {
	var rows, cols int
	fmt.Println("Калькулятор матриц!")

	fmt.Println("Введите количество строк: ")
	fmt.Scan(&rows)
	fmt.Println("Введите количество столбцов: ")
	fmt.Scan(&cols)

	matrix1 := make([][]int, rows)
	for i := 0; i < rows; i++ {
		matrix1[i] = make([]int, cols)
	}

	matrix2 := make([][]int, rows)
	for i := 0; i < rows; i++ {
		matrix2[i] = make([]int, cols)
	}

	fmt.Println("Введите значения для первой матрицы: ")
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("Матрица 1: [%d][%d]: ", i, j)
			fmt.Scan(&matrix1[i][j])
		}
	}

	fmt.Println("Введите значения для второй матрицы: ")

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("Матрица 2: [%d][%d]: ", i, j)
			fmt.Scan(&matrix2[i][j])
		}
	}

	fmt.Println("Ваши матрицы")
	fmt.Println("Матрица 1: ")
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("%d", matrix1[i][j])
		}
		fmt.Println()
	}

	fmt.Println("Матрица 2:")
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("%d", matrix2[i][j])
		}
		fmt.Println()
	}



	//Действия

	fmt.Println("Выберите действие: \n 1)Сложение матриц \n 2)Вычитание матриц \n 3)Умножение матриц")
	var deystviye int
	fmt.Scan(&deystviye)

	if deystviye == 1 {
		fmt.Println("Сложение матриц. Итоговая матрица: ")
		for i := 0; i < rows; i++ {
			for j := 0; j < cols; j++ {
				result := matrix1[i][j] + matrix2[i][j]
				fmt.Printf("%d", result)
			}
			fmt.Println()
		}
	} else if deystviye == 2{
		fmt.Println("Вычитание матриц. Итоговая матрица: ")
		for i := 0; i < rows; i++ {
			for j := 0; j < cols; j++ {
				result := matrix1[i][j] - matrix2[i][j]
				fmt.Printf("%d", result)
			}
			fmt.Println()
		}
	} else if deystviye == 3{
		fmt.Println("Умножение матриц. Итоговая матрица: ")
		for i := 0; i < rows; i++ {
			for j := 0; j < cols; j++ {
				result := matrix1[i][j] * matrix2[i][j]
				fmt.Printf("%d", result)
			}
			fmt.Println()
		}
	} else{
		fmt.Println("Неверное действие")
	}
}
