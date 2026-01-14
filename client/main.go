package main

import (
	"circuit_breaker/client/config"
	"circuit_breaker/client/handler"
	"circuit_breaker/client/request"
	"fmt"
	"net/http"
)

func main() {
	circuitBreaker := config.CircuitBreakerConfig()
	request := request.NewHttpRequest(circuitBreaker, http.Client{}, "http://localhost:8082/api/v1/ping")
	handler := handler.NewHandler(*request)

	http.HandleFunc("/api/v1/ping", handler.Ping)
	fmt.Println("Client Application Running .")
	http.ListenAndServe(":8080", nil)
}
