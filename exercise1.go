package main

import (
	"net/http"
	//"fmt"
)

func pinghandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprint(w, "pong")
	w.Write([]byte("pong"))
}
