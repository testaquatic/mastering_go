package main

import "fmt"

func main() {
	// 사용자 입력 받기
	fmt.Printf("Please give me your nmae: ")
	var name string
	fmt.Scanln(&name)
	fmt.Println("Your name is", name)
}