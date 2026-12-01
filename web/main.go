package main

import (
	"html/template"
	"log"
	"net/http"
)

type Student struct {
	NIM   string
	Name  string
	Score int
}

// Parse all HTML templates once, when the program starts.
var tpl = template.Must(template.ParseGlob("templates/*.html"))

func main() {
	mux := http.NewServeMux() // the router: URL -> function
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from Go!"))
	})
	mux.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
		list := []Student{{"2301001", "Andi", 80}, {"2301002", "Siti <b>", 80}}
		err := tpl.ExecuteTemplate(w, "students.html", list)
		if err != nil {
			log.Println("Template error:", err)
		}
	})
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		mesasge := "Hello, " + name + "!"
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(mesasge))

	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
