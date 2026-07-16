package main

import (
	"fmt"
	"string"
)

func main() {
	// rune(default 32
	var myString string = "Hèllo, World!"
	var myStringIndex = myString[1]
	fmt.Println(myStringIndex)
	fmt.Println(myStringIndex)
	fmt.Printf("t0: %v  + First character: %c\n", myStringIndex)
	for index, value := range myString {
		fmt.Printf("Index: %d, Value: %c       ", index, value)
		fmt.Println(index, value)
	}

	var myString2 = []rune("Hèllo, World!")
	var myStringIndex2 = myString2[1]
	fmt.Println(myStringIndex2)
	fmt.Printf("First rune: %c\n", myStringIndex2)

	// String builder faster for concatenation
	var myStringBuilder string.Builder
	myStringBuilder.WriteString("Hello, ")
	myStringBuilder.WriteString("World!")
	fmt.Println(myStringBuilder.String())

}
