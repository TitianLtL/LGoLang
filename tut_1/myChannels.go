package main

import "fmt"

func main() {
	// channel
	var myChannel = make(chan int)

	go process(myChannel)
	for i := range myChannel {
		fmt.Println(i)
	}
}

func process(myc chan int) {
	defer close(myc)
	for i := 0; i < 10; i++ {
		myc <- i
	}

}
