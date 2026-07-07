package main 

import (
	"net/http"
)
func main() {
	http.HandleFunc("/",homeHandler)
	http.HandleFunc("/hello",queryhandler)
	http.HandleFunc("/count",TextCounter)
	http.HandleFunc("/calculate", CalculateHandler)
	http.HandleFunc("/agent",Agent)
	http.HandleFunc("/dashboard", DashboardHandler)
	http.HandleFunc("/legacy",LegacyHandler)
	http.HandleFunc("/v2",v2Handler)
	http.ListenAndServe(":8080",nil)
}