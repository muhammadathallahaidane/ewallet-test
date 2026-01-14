package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func InitDB() *sql.DB {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), 
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), 
		os.Getenv("DB_NAME"))

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Could not connect to database: ", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Database unreachable: ", err)
	}

	return db
}