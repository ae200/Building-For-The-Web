package main

import (
	//"encoding/json"
	"fmt"
	"net/http"
)

var citypopulations = map[string]int {
	"Sittingbourne": 456000,
	"Canterbury": 650000,
	"Ashford": 980000, 
}

func index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	for name, population := range citypopulations {
		fmt.Fprintf(w, "<h2>%s: %d</h2>", name, population)
	}
}

func main() {
	// Registering the "index" handler function to the "/" route (e.g., "https://example.com/",  "http://localhost:3000/", etc.)
	http.HandleFunc("/", index)
	
    
	fmt.Println("Server is starting on port 3000...")
	http.ListenAndServe(":3000", nil)
}