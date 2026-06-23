package main

import (
	"fmt"
	"io"
	"net/http"
)

func countHandle(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprint(w, "Send a POST request")
	} else if r.Method == "POST" {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "bad request", http.StatusMethodNotAllowed)
			return
		}
		fmt.Fprintf(w, "%d", len(body))

	}
}
