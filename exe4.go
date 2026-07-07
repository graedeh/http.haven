package main 

import (
	"net/http"
	"strconv"
	"fmt"
)
func CalculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed",http.StatusMethodNotAllowed)
		return
	}
	op := r.URL.Query().Get("op")
	astr := r.URL.Query().Get("a")
	bstr := r.URL.Query().Get("b")

	a, err := strconv.Atoi(astr)
	if err != nil {
		http.Error(w, "invalid value for a",http.StatusBadRequest)
		return
	}
	b, err := strconv.Atoi(bstr) 
	if err != nil {
		http.Error(w, "invalid value for b",http.StatusBadRequest)
		return
	}
	var result int 
	if op == "add" {
		result = a + b 
	}else if op == "subtract"{
		result = a - b
	}else if op == "multiply" {
		result = a * b 
	}else{
		http.Error(w, "invalid operation", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "result: %d\n",result)
}

