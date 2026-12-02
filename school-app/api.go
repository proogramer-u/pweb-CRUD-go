package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
)

// StudentJSON is the shape of a student in the API, for both responses and requests.
type StudentJSON struct {
	ID      int    `json:"id"`
	NIM     string `json:"nim"`
	Name    string `json:"name"`
	MajorID int    `json:"major_id"`
	Major   string `json:"major"` // filled by the JOIN, ignored on input
}
type MajorJSON struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type MeJSON struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	CSRFToken string `json:"csrf_token"`
}

// ---------- JSON helpers ----------
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// readJSON decodes the request body into dst. It writes the error response
// itself and returns false when the body is unusable.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // a typo such as "nmae" is an error, not silently ignored
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "Request body is too large.")
			return false
		}
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON: only one object is allowed.")
		} else {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeError(w, http.StatusRequestEntityTooLarge, "Request body is too large.")
			} else {
				writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			}
		}
		return false
	}
	return true
}

// pathID reads the {id} part of the URL, for example /api/students/5.
func pathID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

// ---------- Guards: like requireLogin, but they answer in JSON ----------
func apiRequireLogin(next protectedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := currentSession(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Login required.") // 401: who are you?
			return
		}
		if !csrfOK(r, s) {
			writeError(w, http.StatusForbidden, "Invalid or missing CSRF token.")
			return
		}
		next(w, r, s)
	}
}
func apiRequireAdmin(next protectedHandler) http.HandlerFunc {
	return apiRequireLogin(func(w http.ResponseWriter, r *http.Request, s Session) {
		if !s.IsAdmin() {
			writeError(w, http.StatusForbidden, "Admins only.") // 403: known, but not allowed
			return
		}
		next(w, r, s)
	})
}

// ---------- Login ----------
func apiLoginHandler(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if wait := loginLimiter.blocked(ip); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "Too many failed attempts. Try again later.")
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	s, ok, err := authenticate(in.Username, in.Password)
	if err != nil {
		log.Println(err)
		writeError(w, http.StatusInternalServerError, "Server error.")
		return
	}
	if !ok {
		loginLimiter.fail(ip)
		writeError(w, http.StatusUnauthorized, "Incorrect username or password.")
		return
	}
	loginLimiter.reset(ip)
	s = startSession(w, s)
	writeJSON(w, http.StatusOK, meOf(s))
}
func meOf(s Session) MeJSON {
	return MeJSON{ID: s.UserID, Username: s.Username, Role: s.Role, CSRFToken: s.CSRF}
}
func apiMeHandler(w http.ResponseWriter, r *http.Request, s Session) {
	writeJSON(w, http.StatusOK, meOf(s))
}
func apiLogoutHandler(w http.ResponseWriter, r *http.Request, s Session) {
	endSession(w, r)
	w.WriteHeader(http.StatusNoContent)
}

const studentSelect = `
SELECT s.id, s.nim, s.name, s.major_id, m.name
FROM students s JOIN majors m ON s.major_id = m.id`

func apiListStudents(w http.ResponseWriter, r *http.Request, _ Session) {
	rows, err := db.QueryContext(r.Context(), studentSelect+" ORDER BY s.id")
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	defer rows.Close()
	list := []StudentJSON{}
	for rows.Next() {
		var st StudentJSON
		if err := rows.Scan(&st.ID, &st.NIM, &st.Name, &st.MajorID, &st.Major); err != nil {
			log.Println(err)
			writeError(w, 500, "Server error.")
			return
		}
		list = append(list, st)
	}
	if err := rows.Err(); err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	writeJSON(w, 200, list)
}

func getStudent(r *http.Request, id int) (StudentJSON, error) {
	var st StudentJSON
	err := db.QueryRowContext(r.Context(), studentSelect+" WHERE s.id = ?", id).
		Scan(&st.ID, &st.NIM, &st.Name, &st.MajorID, &st.Major)
	return st, err
}

func apiGetStudent(w http.ResponseWriter, r *http.Request, _ Session) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, 400, "The id must be a positive number.")
		return
	}
	st, err := getStudent(r, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Student not found.")
	} else if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
	} else {
		writeJSON(w, 200, st)
	}
}

func apiListMajors(w http.ResponseWriter, r *http.Request, _ Session) {
	majors, err := listMajors(r.Context())
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	list := []MajorJSON{}
	for _, m := range majors {
		list = append(list, MajorJSON{ID: m.ID, Name: m.Name})
	}
	writeJSON(w, 200, list)
}

func validateInput(in StudentJSON) string {
	return validateStudent(StudentForm{NIM: in.NIM, Name: in.Name, MajorID: in.MajorID})
}

func apiCreateStudent(w http.ResponseWriter, r *http.Request, _ Session) {
	var in StudentJSON
	if !readJSON(w, r, &in) {
		return
	}
	if msg := validateInput(in); msg != "" {
		writeError(w, 422, msg)
		return
	}
	res, err := db.ExecContext(r.Context(), "INSERT INTO students (nim, name, major_id) VALUES (?, ?, ?)", in.NIM, in.Name, in.MajorID)
	if err != nil {
		writeSaveError(w, err)
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	created, err := getStudent(r, int(id))
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	w.Header().Set("Location", "/api/students/"+strconv.FormatInt(id, 10))
	writeJSON(w, 201, created)
}

func writeSaveError(w http.ResponseWriter, err error) {
	status := 500
	if mysqlErrNo(err) == 1452 || mysqlErrNo(err) == 1062 {
		status = 422
	}
	writeError(w, status, saveError(err))
}

func apiUpdateStudent(w http.ResponseWriter, r *http.Request, _ Session) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, 400, "The id must be a positive number.")
		return
	}
	if _, err := getStudent(r, id); errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Student not found.")
		return
	} else if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	var in StudentJSON
	if !readJSON(w, r, &in) {
		return
	}
	if msg := validateInput(in); msg != "" {
		writeError(w, 422, msg)
		return
	}
	res, err := db.ExecContext(r.Context(), "UPDATE students SET nim = ?, name = ?, major_id = ? WHERE id = ?", in.NIM, in.Name, in.MajorID, id)
	if err != nil {
		writeSaveError(w, err)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	if n == 0 {
		if _, err := getStudent(r, id); errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "Student not found.")
			return
		}
	}
	updated, err := getStudent(r, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Student not found.")
	} else if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
	} else {
		writeJSON(w, 200, updated)
	}
}

func apiDeleteStudent(w http.ResponseWriter, r *http.Request, _ Session) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, 400, "The id must be a positive number.")
		return
	}
	res, err := db.ExecContext(r.Context(), "DELETE FROM students WHERE id = ?", id)
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	if n == 0 {
		writeError(w, 404, "Student not found.")
		return
	}
	w.WriteHeader(204)
}

type APIPage struct{ User Session }

func apiDemoHandler(w http.ResponseWriter, r *http.Request, s Session) {
	renderTemplate(w, "api.html", APIPage{User: s})
}
