package main

import (
	"fmt"
	"net/http"
)
func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET"{
		http.Error(w, "method not allowed",http.StatusMethodNotAllowed)
		return
	}
	key := r.Header.Get("X-API-Key")
	if key != "secret123"{
		http.Error(w, "Unaauthorized", http.StatusUnauthorized)
		return
	}
	fmt.Fprintln(w, "Welcome to the dashboard")
}
