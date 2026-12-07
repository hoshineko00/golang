package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func main() {
	fmt.Println("Server started at http://localhost:3000")

	http.Handle("/Statics/",
		http.StripPrefix(
			"/Statics/",
			http.FileServer(http.Dir("Statics")),
		),
	)

	http.HandleFunc("/", home)

	http.ListenAndServe(":3000", nil)
}

func home(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("Templates/index.html")
	tmpl.Execute(w, nil)
}
