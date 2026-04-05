package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"gorilla/mux"
	
)

var dictionary = map[string]string {
	"Go": "A programming langauge created by Google",
	"Gopher": "A sotware engineer who builds with Go.",
	"Golang": "Another name for Go", 
}

func getDictionary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(dictionary)
	for _, dict := range dictionary {
		fmt.Fprintf(w, "%s\n", dict)
	}
}

func main() {
	// Registering the "index" handler function to the "/" route (e.g., "https://example.com/",  "http://localhost:3000/", etc.)
	router := mux.NewRouter()
	router.HandleFunc("/dictionary", getDictionary).Methods("GET")
	
    
	fmt.Println("Server is starting on port 3000...")
	http.ListenAndServe(":3000", nil)
}