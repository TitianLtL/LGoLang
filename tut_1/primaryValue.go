package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Hello, World!")
	var intArr [3]int32 = [3]int32{1, 2, 3}
	fmt.Println(intArr[1:3])
	fmt.Println(intArr)

	var intSlice []int32 = []int32{3, 4, 5}
	fmt.Printf("Length is %v with capacity %v ", len(intSlice), cap(intSlice))
	fmt.Println()
	// Append a new element to the slice
	intSlice = append(intSlice, 6)
	fmt.Printf("Length is %v with capacity %v ", len(intSlice), cap(intSlice))
	fmt.Println(intSlice)

	// make fucntion
	var intSlice2 []int32 = make([]int32, 5, 10)
	fmt.Printf("Length is %v with capacity %v ", len(intSlice2), cap(intSlice2))
	fmt.Println(intSlice2)

	// map
	var myMap map[string]uint8 = make(map[string]uint8)
	myMap["Adam1"] = 1
	myMap["Bob1"] = 2
	fmt.Println(myMap)

	var intMap map[string]uint8 = map[string]uint8{"Adam": 1, "Bob": 2}
	fmt.Println(intMap)
	// not exist key
	fmt.Println(intMap["jjj"])
	var value, ok = intMap["jjj"]
	if ok {
		fmt.Println(value)
	} else {
		fmt.Println("Key not found intMap")
	}
	delete(myMap, "Adam1")
	fmt.Println(myMap)

	value, ok = myMap["jjj"]
	if ok {
		fmt.Println(value)
	} else {
		fmt.Println("Key not found myMap")
	}
	// loop map
	for key, value := range intMap {
		fmt.Printf(" intMap  Key: %s, Value: %d\n", key, value)
	}
	// loop arry
	for index, value := range intArr {
		fmt.Printf(" intArr  Index: %d, Value: %d\n", index, value)
	}

	// loop  while loop

	var i int32 = 0
	for i < 100 {
		i++
		fmt.Printf(" i = %d\n", i)
	}

	for i := 0; i < 100; i++ {
		var t0 = time.Now()
		fmt.Printf(" t0 %v ,i = %d\n", t0, i)
	}

}
