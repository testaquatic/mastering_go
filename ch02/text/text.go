package main

import "fmt"

func main() {
	aString := "한글 Hello World! €"
	fmt.Println("first character", string(aString[0]))

	// 룬 타입
	// 하나의 룬 문자
	r := '€'
	fmt.Println("As an int32 value:", r)
	// 룬 문자를 텍스트로 변환하기
	fmt.Printf("As a string: %s and as a character: %c\n", r, r)

	// 문자를 룬 형태로 출력하기
	for i, v := range aString {
		fmt.Printf("%d => %x, ",i, v)
	}
	fmt.Println()
}