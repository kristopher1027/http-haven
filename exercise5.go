package main

import (
	"fmt"
	"net/http"
)

func Agenthandler(w http.ResponseWriter, r *http.Request) {
	val := r.Header.Get("User-Agent")
	fmt.Fprintln(w, val)
}
