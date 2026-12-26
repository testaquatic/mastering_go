package main

import (
	"fmt"
	"math"
)

var Global int = 1234
var AnotherGolbal = -5678

func main() {
	var j int
	i := Global + AnotherGolbal
	fmt.Println("Initial j value:", j)
	j = Global
	// math.Abs()의 매개변수는 float64타입이므로
	// 적절하게 타입을 변경한다.
	k := math.Abs(float64(AnotherGolbal))
	fmt.Printf("Global=%d, i=%d, j=%d, k=%.2f.\n", Global, i, j, k)
}