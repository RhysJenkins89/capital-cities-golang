package main

import (
	"fmt"
	"sync"
	"time"
)

var m = sync.Mutex{}
var wg = sync.WaitGroup{}
var dbData = []string{"id1", "id2", "id3", "id4", "id5"}
var results = []string{}

func main() {
	fmt.Println("This is the goroutines file.")
	// Goroutines allow us to run multiple functions concurrently.

	timeZero := time.Now()
	for i := 0; i < len(dbData); i++ {
		wg.Add(1)
		go dbCall(i)
		// Notes for next time:
		// How would I make these calls go in order? I still want the speed -- the total execution time is roughly two seconds -- but I want the items to be placed into the results slice in order. "id1", "id2", "id3", and so on. I might have to use channels.
		// Be able to explain concurrency and paralessism.
	}
	wg.Wait()
	fmt.Printf("\nTotal execution time: %v", time.Since(timeZero))
	fmt.Printf("\nThe results are: %v", results)
}

func dbCall(i int) {
	// Simulated DB call delay
	// var delay float32 = rand.Float32() * 2000
	var delay float32 = 2000
	time.Sleep(time.Duration(delay) * time.Millisecond)
	fmt.Println("The result from the database is:", dbData[i])
	m.Lock()
	results = append(results, dbData[i])
	m.Unlock()
	wg.Done()
}
