package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Println("인수를 제공해주세요.")
		return
	}
	n, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Printf("\"%s\"는 숫자가 아닙니다.\n", args[1])
		return
	}

	input := strconv.Itoa(n)
	fmt.Printf("strconv.Itoa() %s of type %T\n", input, input)
	input = strconv.FormatInt(int64(n), 10)
	fmt.Printf("strconv.FormatInt() %s of type %T\n", input, input)
	input = string(n)
	fmt.Printf("string() %s of type %T\n", input, input)
}
