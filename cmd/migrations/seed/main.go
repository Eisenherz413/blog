package main

import (
	"blog/internal/db"
	"blog/internal/env"
	"blog/internal/store"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	conn, err := db.New(env.Get("DB_ADDR", "postgres://user:adminpassword@localhost:5432/blog"), 3, 3, "10m")
	if err != nil {
		log.Fatal("db connection failed", err)
	}
	defer conn.Close()
	
	s := store.NewStorage(conn)
	db.Seed(s)
}
