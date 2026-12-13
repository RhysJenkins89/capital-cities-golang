package main

import (
	"fmt"
	"log"
	"net/http"
)

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func handler(w http.ResponseWriter, r *http.Request) {
	enableCors(w)
	// w.Header().Set("Content-Type", "application/json")
	// Typing 15, Vim 15, Golang/TypeScript 1h15, AWS 1
	// Go: 	12.5
	// TS:	12.5
	// AWS:   	20
	// Typing:	5
	// Vim:	5
	// The above shows hours spent on each item over a month. It doesn't include weekends or evenings. That is to say, this describes only mornings. Ain't that something. Time.
	// Indeed, I'm presuming that a month contains exactly four weeks and 28 days, which most of them don't.
	// Here's another idea: wake up at the same time every weekday. I could probably afford a little bit of leeway on the weekends. Or perhaps not. But let's talk about that later.
	// Evening: languages, exercises, software, software, and more software. And dinner. That's quite important as well. Exercise, shower, etc 1h30, dinner 30, languages 1h30, cities 1, reading 30
	// Plan the day that you want to have. It's not a bloody prison.
	// w.Write({test: "This is a test json object"})
	// Onto paper: exercise, languages, software, work
	fmt.Fprintf(w, "Hello there! This is the %s route.", r.URL.Path[1:])
}

func main() {
	fmt.Println("Server listening on port 8080.")
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
