package main 

import (
	"net/http"
	"fmt"
)
func Agent(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET"{
		http.Error(w, "method not allowed",http.StatusMethodNotAllowed)
		return
	}
	UserAgent := r.Header.Get("User-Agent")
	if UserAgent == ""{
		fmt.Fprint(w, "No User-Agent was provided")
		return
	}
	fmt.Fprintf(w, "You are visiting us using %s\n", UserAgent)
}