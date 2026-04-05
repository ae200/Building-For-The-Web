package main

import (
	"fmt"
	"net/http"
)

var cities = []string{"Tokyo", "Delhi", "Shanghai", "Sao Paulo", "Mexico City"}

func index(w http.ResponseWriter, r *http.Request) {
	// "Fprintf" formats and writes to w
	fmt.Fprintf(w, "Main page\n")
}

func cityList(w http.ResponseWriter, r *http.Request) {
	// "Fprintf" formats and writes to w
	fmt.Fprintf(w, "List of most populous cities:\n")

	for _, city := range cities {
		fmt.Fprintf(w, "%s\n", city)
	}
}

func main() {
	// Registering the "index" handler function to the "/" route (e.g., "https://example.com/",  "http://localhost:3000/", etc.)
	http.HandleFunc("/", index)
	// Registering the "contact" handler function to the "/contact" route (e.g., "https://example.com/contact",  "http://localhost:3000/contact", etc.)
	http.HandleFunc("/citylist", cityList)
    
	fmt.Println("Server is starting on port 3000...")
	http.ListenAndServe(":3000", nil)
}