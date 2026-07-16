package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Locking StrategyStrictly exclusive (One at a time)
// Best Used ForWrite-heavy or balanced workloads
// ComplexityExtremely simple, low overhead
var mu = sync.Mutex{} //  = java syncy

// concurrnecy mutex
var dbData = []string{"Adam", "Bob", "Charlie", "David", "Eve"}
var wg = sync.WaitGroup{} // wait for all threads to finish back to main thread
var results = []string{}

func main() {

	var t0 = time.Now()

	for i := 0; i < len(dbData); i++ {
		wg.Add(1)
		go dbCall(i) // mitul thread
	}
	wg.Wait()
	fmt.Printf("Total time taken: %v\n", time.Since(t0))
	fmt.Printf("Results: %v\n", results)
}

func dbCall(i int) {
	// simulate a db call
	var delay float32 = rand.Float32() * 1000
	time.Sleep(time.Duration(delay) * time.Millisecond)
	fmt.Printf("dbCall took   %f seconds\n", dbData[i])
	mu.Lock() // syncy lock
	results = append(results, dbData[i])
	mu.Unlock() // syncy unlock
	wg.Done()
}
