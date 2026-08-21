package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "running test")
	})

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
