package main

import "fmt"

func main() {
	var p *int32 = new(int32)
	var i int32 = 10
	// assign the address of i to p
	p = &i
	// assign the value of i to the address pointed by p
	*p = 100
	println(*p)
	// i is now 100
	println(i)
	// slice is also use pointer
	var intSlice []int32 = []int32{1, 2, 3}
	var copySlice []int32 = intSlice
	copySlice[1] = 100
	fmt.Println("mt.Println original: %c", intSlice)
	println(" buildin println original: %v", intSlice)

	fmt.Println(" copy: %v", copySlice[1])

	var thing1 = [5]float64{1.0, 2.0, 3.0, 4.0, 5.0}

	var thing2 = square(thing1)
	var thing3 = square2(&thing1)
	println("thing1: %v", &thing1)
	println("thing2: %v", &thing2)
	println("thing3: %p", &thing3)
}

//double memory usage, because thing1 and thing2 are two different arrays
func square(thing2 [5]float64) [5]float64 {
	for i := 0; i < len(thing2); i++ {
		thing2[i] = thing2[i] * thing2[i]
	}

	return thing2
}

// same memory usage, not working
func square2(thing2 *[5]float64) *[5]float64 {
	for i := 0; i < len(thing2); i++ {
		thing2[i] = thing2[i] * thing2[i]
	}

	return thing2
}
