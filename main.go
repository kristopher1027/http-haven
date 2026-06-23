package main

import (
	"fmt"
	"net/http"
)

func main() {
	//http.HandleFunc("/", pinghandler)
	http.HandleFunc("/ping", pinghandler)
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/count", countHandle)
	http.HandleFunc("/calculate", calculate)
	http.HandleFunc("/agent", Agenthandler)
	http.HandleFunc("/dashboard", dashboardHandler)
	http.HandleFunc("/legacy", legacyHandler)
	http.HandleFunc("/v2", v2handler)

	fmt.Println("server is running http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
