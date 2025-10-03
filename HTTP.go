package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	favicon := func(_ http.ResponseWriter, _ *http.Request) {
		//Do nothing
	}
	response := func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello there ")               // Print to webpage
		fmt.Println(r.Method, "request for", r.URL) // Print to console
	}
	exit := func(_ http.ResponseWriter, _ *http.Request) {
		os.Exit(0)
	}

	http.HandleFunc("/favicon.ico", favicon) // Used "/favicon.ico" else "/" sends two requests, for both / and the favicon
	http.HandleFunc("/", response)           // This second Handle then captures all other requests
	http.HandleFunc("/exit", exit)           // Except for /exit as this HandleFunc os.Exit's the app

	http.Handle("/test", new(justAnyType))

	http.ListenAndServe(":8080", nil)
}

type justAnyType struct{}

func (a *justAnyType) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "test test test ")           // Print to webpage
	fmt.Println(r.Method, "request for /test") // Print to console
}
