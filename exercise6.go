package main

import (
	"fmt"
	"net/http"
)

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	val := r.Header.Get("X-API-Key")
	if val != "secret123" {
		http.Error(w, "401 reject bad keys", http.StatusUnauthorized)
	}
	fmt.Fprintln(w, "Welcome")
}
