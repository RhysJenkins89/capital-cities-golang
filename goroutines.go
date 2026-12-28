package main

import (
	"fmt"
	"sync"
	"time"
)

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
	results = append(results, dbData[i])
	wg.Done()
}
