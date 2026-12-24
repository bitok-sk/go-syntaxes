package main

import "fmt"

func calculate(a, b, c int) int {
	results := a * b * c
	return results
}
func main() {
	re := calculate(2, 34, 5)
	if re >= 500 {
		fmt.Println("Approaching 1000")
	} else {
		fmt.Println("Not close mr luke wait or try another multplication ")
	}
	fmt.Println("The results is :", re)
}
