package main

import "fmt"

func main() {
	//declare variable
	var a = 4
	fmt.Printf("a = %d \n", a)
	a = a + 1
	fmt.Printf("a+1 =%d \n", a)
	a++
	fmt.Printf("a++ =%d \n", a)
	// decrement
	fmt.Println("Lets decrement from here")
	a = a - 1
	fmt.Printf("a -1 =%d \n", a)
	a--
	fmt.Printf("a++ =%d \n", a)

}
