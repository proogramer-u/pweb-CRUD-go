package main

import (
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserRow struct {
	ID       int
	Username string
	Role     string
}

type UsersPage struct {
	User    Session
	Users   []UserRow
	Message string
	Success bool
}

func usersHandler(w http.ResponseWriter, r *http.Request, s Session) {
	page := UsersPage{User: s}
	if r.Method == http.MethodPost {
		username := strings.TrimSpace(r.PostFormValue("username"))
		password := r.PostFormValue("password")
		role := r.PostFormValue("role")
		switch {
		case username == "":
			page.Message = "Username is required."
		case len(password) < 6:
			page.Message = "Password must be at least 6 characters."
		case role != "admin" && role != "staff":
			page.Message = "Invalid role."
		default:
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				page.Message = "Password is too long."
				break
			}
			_, err = db.ExecContext(r.Context(),
				"INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
				username, string(hash), role)
			switch {
			case err == nil:
				page.Message, page.Success = "User added successfully.", true
			case mysqlErrNo(err) == 1062:
				page.Message = "Username is already taken."
			default:
				log.Println(err)
				page.Message = "Could not add the user."
			}
		}
	}

	rows, err := db.QueryContext(r.Context(), "SELECT id, username, role FROM users ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var user UserRow
		if err := rows.Scan(&user.ID, &user.Username, &user.Role); err != nil {
			serverError(w, err)
			return
		}
		page.Users = append(page.Users, user)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	renderTemplate(w, "users.html", page)
}
