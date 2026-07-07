package main 

import (
	"net/http"
	"fmt"
)
func LegacyHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w,r,"/v2",http.StatusMovedPermanently)
}
func v2Handler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w,"welcome to version 2")
}
func Method(w http.ResponseWriter, r *http.Request){
	if r.Method != "GET"{
		http.Error(w, "method not allowed",http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "WELCOME TO VERSION 2")
}
