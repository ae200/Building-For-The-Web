package main 

import (
	"fmt"
	"net/http"
)

func index(w http.ResponseWriter, r *http.Request) {
	// "Fprintf" formats and writes to w
	fmt.Fprintf(w, "<h1>Contact Info</h1>")
}

func contact(w http.ResponseWriter, r *http.Request) {
	// This handler writes HTML to w
	fmt.Fprintf(w, "Hello World: ]")
}


func main() {
	// Registering the "index" handler function to the "/" route (e.g., "https://example.com/",  "http://localhost:3000/", etc.)
	http.HandleFunc("/", index)
	// Registering the "contact" handler function to the "/contact" route (e.g., "https://example.com/contact",  "http://localhost:3000/contact", etc.)
	http.HandleFunc("/contact", contact)
    
	fmt.Println("Serve is starting...")
	http.ListenAndServe(":3000", nil)
}
