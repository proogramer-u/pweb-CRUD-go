package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

func connectDB() error {
	dsn := os.Getenv("SCHOOL_DB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4"
	}

	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("configure MySQL connection: %w", err)
	}
	if err := conn.Ping(); err != nil {
		conn.Close()
		return fmt.Errorf("connect to MySQL: %w", err)
	}
	db = conn
	return nil
}

// mysqlErrNo returns the MySQL error number inside err (0 if there is none).
// 1062 = duplicate value in a UNIQUE column
// 1452 = FOREIGN KEY check failed (the parent row does not exist)
func mysqlErrNo(err error) uint16 {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number
	}
	return 0
}
