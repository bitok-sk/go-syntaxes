package main

import (
	"fmt"
	"math/rand"
)

func main() {
	//define variables here
	fmt.Println("SLice define here")
	var numbers []int
	numbers = make([]int, 5)
	matrix := make([][]int, 3*3)
	//insert data
	fmt.Println("Inserted slice data here")
	for i := 0; i < 5; i++ {
		numbers[i] = rand.Intn(100)

	}
	//matrix data
	fmt.Println("Data matrix inserted Here")
	for i := 0; i < 3; i++ {
		matrix[i] = make([]int, 3)
		for j := 0; j < 3; j++ {
			matrix[i][j] = rand.Intn(100)
		}
	}
	fmt.Println("Dta displayed here")
	for j := 0; j < 5; j++ {
		fmt.Println(numbers[j])
	}
	fmt.Println("Display 2d data here")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Println(matrix[i][j])
		}
	}

}
