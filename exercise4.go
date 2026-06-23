package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func calculate(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/calculate" {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}
	opp := r.URL.Query().Get("op")
	astr := r.URL.Query().Get("a")
	bstr := r.URL.Query().Get("b")

	a, errA := strconv.Atoi(astr)
	if errA != nil {
		http.Error(w, " 400 Bad Request: invalid result 'a'", http.StatusBadRequest)
		return
	}
	b, errB := strconv.Atoi(bstr)
	if errB != nil {
		http.Error(w, " 400 Bad Request: Invalid of missing parameter 'b'", http.StatusBadRequest)

		return
	}
	var result int
	switch opp {
	case "add":
		result = a + b
	case "substact":
		result = a - b
	case "multiply":
		result = a * b

	default:
		http.Error(w, "400 Bad Request : uNKNOWN Operation", http.StatusBadRequest)
		return

	}
	fmt.Fprintf(w, "Result: %d", result)

}
