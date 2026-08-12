package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello World")
}

func main() {
	http.HandleFunc("/", helloHandler)

	log.Println("listening on :9123")
	if err := http.ListenAndServe(":9123", nil); err != nil {
		log.Fatal(err)
	}
}
