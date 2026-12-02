package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

var tpl = template.Must(
	template.New("").Funcs(template.FuncMap{
		"inc": func(i int) int { return i + 1 },
	}).ParseGlob("templates/*.html"))

func main() {
	if err := connectDB(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	go cleanupSessions()
	log.Println("Server running at http://localhost:8080")
	srv := &http.Server{
		Addr: ":8080", Handler: securityHeaders(limitBody(newMux())),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	// Public pages
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/logout", logoutHandler)
	mux.HandleFunc("POST /api/login", apiLoginHandler)
	// Logged-in users only
	mux.HandleFunc("GET /{$}", requireLogin(indexHandler))
	mux.HandleFunc("/create", requireLogin(createHandler))
	mux.HandleFunc("/edit", requireLogin(editHandler))
	mux.HandleFunc("POST /delete", requireAdmin(deleteHandler))
	mux.HandleFunc("/users", requireAdmin(usersHandler))
	mux.HandleFunc("GET /api-demo", requireLogin(apiDemoHandler))
	mux.HandleFunc("GET /api/me", apiRequireLogin(apiMeHandler))
	mux.HandleFunc("POST /api/logout", apiRequireLogin(apiLogoutHandler))
	mux.HandleFunc("GET /api/majors", apiRequireLogin(apiListMajors))
	mux.HandleFunc("GET /api/students", apiRequireLogin(apiListStudents))
	mux.HandleFunc("GET /api/students/{id}", apiRequireLogin(apiGetStudent))
	mux.HandleFunc("POST /api/students", apiRequireLogin(apiCreateStudent))
	mux.HandleFunc("PUT /api/students/{id}", apiRequireLogin(apiUpdateStudent))
	mux.HandleFunc("DELETE /api/students/{id}", apiRequireAdmin(apiDeleteStudent))
	return mux
}

func renderTemplate(w http.ResponseWriter, name string, page any) {
	if err := tpl.ExecuteTemplate(w, name, page); err != nil {
		log.Println(err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "Server error", http.StatusInternalServerError)
}
