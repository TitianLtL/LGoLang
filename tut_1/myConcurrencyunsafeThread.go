package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var dbData = []string{"Adam", "Bob", "Charlie", "David", "Eve"}
var wg = sync.WaitGroup{}
var results = []string{}

func main() {

	var t0 = time.Now()

	for i := 0; i < len(dbData); i++ {
		wg.Add(1)
		go dbCall(i)
	}
	wg.Wait()
	fmt.Printf("Total time taken: %v\n", time.Since(t0))
	fmt.Printf("Results: %v\n", results)
}

func dbCall(i int) {
	// simulate a db call
	var delay float32 = rand.Float32() * 1000
	time.Sleep(time.Duration(delay) * time.Millisecond)
	fmt.Printf("dbCall took %f seconds\n", dbData[i])
	results = append(results, dbData[i])
	wg.Done()
}
