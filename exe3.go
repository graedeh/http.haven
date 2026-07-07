package main

import (
	"fmt"
	"net/http"
	"io"
)
func TextCounter(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		fmt.Fprintln(w, "send a post request and text to be counted")
		return
	}
	if r.Method == "POST" {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "faild to read body",http.StatusInternalServerError)
			return
		}
		count  := len(data)
		fmt.Fprintln(w, count)
	}
	http.Error(w,"method not allowed",http.StatusMethodNotAllowed)
}
