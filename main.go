package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Server started at http://localhost:3000")

	http.Handle("/statics/",
		http.StripPrefix("/statics/",
			http.FileServer(http.Dir("statics")),
		),
	)

	http.Handle("/js/",
		http.StripPrefix("/js/",
			http.FileServer(http.Dir("js")),
		),
	)

	http.Handle("/manuals/",
		http.StripPrefix("/manuals/",
			http.FileServer(http.Dir("manuals")),
		),
	)

	http.HandleFunc("/", home)
	http.HandleFunc("/tool", tool)

	log.Fatal(http.ListenAndServe(":3000", nil))
}

func home(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func tool(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/tool.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
