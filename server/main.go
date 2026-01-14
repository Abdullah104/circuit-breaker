package main

import (
	"fmt"
	"net/http"
)

func ping(rw http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(rw, "pong from server")
}

func main() {
	http.HandleFunc("/api/v1/ping", ping)
	fmt.Println("Server application running.")
	http.ListenAndServe(":8082", nil)
}
