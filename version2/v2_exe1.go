package main

import (
	"fmt"
	"net/http"
)
func MethodInspector(w http.ResponseWriter, r *http.Request) {
	method := r.Method 
		fmt.Fprint(w, "you made a %s request.", method)
	}
func main() {
	http.HandleFunc("/method-inspector",MethodInspector)
	http.ListenAndServe(":8080", nil)
}