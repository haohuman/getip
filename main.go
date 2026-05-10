package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func handler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintf(w, "Hi there, I love %s!", r.URL.Path[1:])
	fmt.Fprintf(w, "remote addr: %s\n", r.RemoteAddr)
	fmt.Fprintf(w, "X-REAL-IP: %s\n", r.Header.Get("X-REAL-IP"))
	fmt.Fprintf(w, "X-FORWARDED-FOR: %s\n", r.Header.Get("X-FORWARDED-FOR"))
	fmt.Fprintf(w, "X-ORIGINAL-FORWARDED-FOR: %s\n", r.Header.Get("X-ORIGINAL-FORWARDED-FOR"))
	fmt.Fprintf(w, "X-Real-IP: %s\n", r.Header.Get("X-Real-IP"))
	fmt.Fprintf(w, "X-Forwarded-For: %s\n", r.Header.Get("X-Forwarded-For"))

	// headers
	fmt.Fprintf(w, "\n-------HEADER INFORMATIONS:-------\n")
	for k, v := range r.Header {
		fmt.Fprintf(w, "%s: %s\n", k, v)
	}

	fmt.Fprintf(w, "\n-------X-Forwarded-For Values:-------\n")
	fmt.Fprintf(w, "X-Forwarded-For: %s\n", strings.Join(r.Header.Values("X-Forwarded-For"), ","))
}

func main() {
	http.HandleFunc("/", handler)
	port := "8080"
	log.Println("Listening on port " + port)
	log.Println("http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
