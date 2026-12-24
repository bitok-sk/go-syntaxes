package main

import (
	"fmt"
	"math"
)

func main() {
	a := 2.4
	b := 1.6
	c := math.Pow(a, 2)
	fmt.Printf("%.2f^%d=%.2f", a, 2, c)
	d := math.Sin(a)
	fmt.Printf("Sin(%.2f)=%.f\n", a, d, b)
	e := math.Cos(b)
	fmt.Printf("Cos(%.2f)=%.f\n", b, e)

}
