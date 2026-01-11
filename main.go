package main

import (
	"fmt"
	response "http_server/response"
	http "net/http"
	"strconv"
)

type Result[T any] struct {
	Data T `json:"data,omitempty"`
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, world!\n")
	})
	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		a, _ := strconv.Atoi(r.FormValue("a"))
		b, _ := strconv.Atoi(r.FormValue("b"))
		result := Result[int]{Data:  a + b}
		response.OK(w, result)
	})
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)
}
