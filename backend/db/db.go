package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var Conn *sql.DB

func InitDB() {
	// Try to load .env from different depths depending on where the command is run
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	// Provide fallbacks for local dev without docker
	if host == "" {
		host = "localhost"
		port = "5432"
		user = "root"
		password = "password"
		dbname = "timoerjauh"
	}

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	Conn, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Error opening database: ", err)
	}

	err = Conn.Ping()
	if err != nil {
		log.Println("Cannot connect to DB yet (it might be starting up).")
	} else {
		log.Println("Successfully connected to the database!")
	}
}
