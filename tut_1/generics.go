package main

import "fmt"

func main() {

	//var intSlice = []int{1, 2, 3}
	var intSlice = []float32{1.1, 2.2, 3.3}
	fmt.Printf("%.2f\n", sumSlice(intSlice))
}

//https://www.youtube.com/watch?v=8uiZC0l4Ajw  53

func sumSlice[T int | float32 | float64](slice []T) T {
	var sum T
	for _, v := range slice {
		sum += v
	}
	return sum
}

/*
func sumIntSlice(slice []int) int {
	var sum int
	for _, v := range slice {
		sum += v
	}
	return sum
}

func sumFloat32Slice(slice []float32) float32 {
	var sum float32
	for _, v := range slice {
		sum += v
	}
	return sum
}

func sumFloat64Slice(slice []float64) float64 {
	var sum float64
	for _, v := range slice {
		sum += v
	}
	return sum
}
*/
