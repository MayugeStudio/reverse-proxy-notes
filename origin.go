package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] receive request %s\n", r.Method, r.RequestURI)
		io.WriteString(w, "Hello from Origin Server")
	})

	log.Println("Origin Serer start at :9001")
	log.Fatalln(http.ListenAndServe(":9001", nil))
}
