package main  

import (  
    "fmt"  
    "net/http"  
)  

func showContactPage(w http.ResponseWriter, r *http.Request) {  
    http.ServeFile(w, r, "path/to/file/contact.html")  
}  

func main() {  
    http.HandleFunc("/", showContactPage)  

    fmt.Println("Server is starting...")  
    http.ListenAndServe(":3000", nil)  
}  