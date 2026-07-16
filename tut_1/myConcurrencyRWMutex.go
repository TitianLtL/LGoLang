package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

//Locking StrategyStrictly  Exclusive for writes
// Best Used Read-heavy workloads
//Complexity Higher internal overhead, more bug surface

var mu = sync.RWMutex{} //  = java syncy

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

	save(dbData[i])
	read()
	wg.Done()
}

func save(result string) {
	mu.Lock() // save lock
	fmt.Printf("The current save is %s\n", result)
	results = append(results, result)
	mu.Unlock() // save unlock
}

func read() {
	mu.RLock() // read lock
	fmt.Printf("The current reading is %s\n", results)
	mu.RUnlock()
}
