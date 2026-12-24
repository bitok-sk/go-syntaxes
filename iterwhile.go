package main

import "fmt"

func main() {
	//iteration-while
	//go doesnt provide while syntax -we can use for
	i := 0
	for i < 5 {
		fmt.Println(i)
		i++
	}
}
