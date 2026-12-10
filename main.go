package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	_ "modernc.org/sqlite"
)

type Report struct {
	ID      int
	Tanggal string
	Hasil   string
}

var db *sql.DB

func main() {
	db, _ = sql.Open(
		"sqlite",
		"data.db",
	)

	db.Exec(`
CREATE TABLE IF NOT EXISTS history(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tanggal TEXT,
    hasil TEXT
)
`)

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
	http.HandleFunc("/save", save)
	http.HandleFunc("/history", history)
	http.HandleFunc("/delete", deleteHistory)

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

func save(
	w http.ResponseWriter,
	r *http.Request,
) {

	hasil := r.FormValue("hasil")

	_, err := db.Exec(
		`
        INSERT INTO history(
            tanggal,
            hasil
        )
        VALUES(
            datetime('now'),
            ?
        )
        `,
		hasil,
	)

	if err != nil {
		fmt.Fprint(w, err)
		return
	}

	fmt.Fprint(w, "OK")
}

func history(
	w http.ResponseWriter,
	r *http.Request,
) {

	rows, err := db.Query(`
        SELECT
            id,
            tanggal,
            hasil
        FROM history
        ORDER BY id DESC
    `)

	if err != nil {
		http.Error(w, err.Error(),
			http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	var reports []Report

	for rows.Next() {

		var report Report

		err := rows.Scan(
			&report.ID,
			&report.Tanggal,
			&report.Hasil,
		)

		if err != nil {
			http.Error(w, err.Error(),
				http.StatusInternalServerError)
			return
		}

		reports = append(
			reports,
			report,
		)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, err.Error(),
			http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/history.html",
	)

	if err != nil {
		http.Error(w, err.Error(),
			http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, reports)
}

func deleteHistory(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method Not Allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	idStr := r.FormValue("id")

	if idStr == "" {
		http.Error(
			w,
			"ID tidak ditemukan",
			http.StatusBadRequest,
		)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(
			w,
			"ID tidak valid",
			http.StatusBadRequest,
		)
		return
	}

	if id <= 0 {
		http.Error(
			w,
			"ID harus lebih besar dari 0",
			http.StatusBadRequest,
		)
		return
	}

	result, err := db.Exec(
		"DELETE FROM history WHERE id = ?",
		id,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	rowsAffected, err := result.RowsAffected()

	if err == nil && rowsAffected == 0 {
		http.Error(
			w,
			"Data tidak ditemukan",
			http.StatusNotFound,
		)
		return
	}

	http.Redirect(
		w,
		r,
		"/history",
		http.StatusSeeOther,
	)
}
