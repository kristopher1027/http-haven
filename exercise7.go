package main

import (
	"fmt"
	"net/http"
)

func legacyHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/legacy" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, "/v2", http.StatusMovedPermanently)

}
func v2handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v2" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	fmt.Fprint(w, "Welcome to version 2")
}
