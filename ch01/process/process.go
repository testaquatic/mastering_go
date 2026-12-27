package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	var args = os.Args
	var total, nInts, nFloats int
	invalid := make([]string, 0)

	for _, k := range args[1:] {
		// 값이 정수인가?
		_, err := strconv.Atoi(k)
		if err == nil {
			total++
			nInts++
			continue
		}

		// 부동소수점인가?
		_, err = strconv.ParseFloat(k, 64)
		if err == nil {
			total++
			nFloats++
			continue
		}

		// 유효한 숫자가 아니다
		invalid = append(invalid, k)
	}

	fmt.Printf("#read: %d #ints: %d #floats: %d\n", total, nInts, nFloats)
	if len(invalid) > total {
		fmt.Println("Too much invalid input:", len(invalid))
		for _, v := range invalid {
			fmt.Println(v)
		}
	}
}