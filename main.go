package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello World")
}

func helloQoveryHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello Qovery")
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/hello-qovery", helloQoveryHandler)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
