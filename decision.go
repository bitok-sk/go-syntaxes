package main

import "fmt"

func main() {
	var (
		a = 5
		b = 8
	)
	if a > b || a-b < a {
		fmt.Println("Hello yoo its True")

	} else {
		fmt.Println("Heello try again man you might get theses")
	}
}
