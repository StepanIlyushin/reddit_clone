package main

import (
	"net/http"
	"log"
)

func handleFavicon(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./static/html/favicon.ico")

}

func handleManifest(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./static/html/manifest.json")
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./static/html/index.html")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s\n", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.HandleFunc("/favicon.ico", handleFavicon)
	mux.HandleFunc("/manifest.json", handleManifest)
	mux.HandleFunc("/", handleIndex)
	err := http.ListenAndServe(":8080", loggingMiddleware(mux))
	if err != nil {
		log.Fatal(err)
	}
}
