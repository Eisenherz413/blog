package main

import (
	"blog/internal/db"
	"blog/internal/env"
	"blog/internal/store"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("no .env provided:, %v", err)
	}
	cfg := config{
		addr: env.Get("ADDR", ":8080"),
		db: dbConfig{
			addr:         env.Get("DB_ADDR", "postgres://user:adminpassword@localhost/blog?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.Get("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	db, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleConns,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		log.Panic(err)
	}
	defer db.Close()
	store := store.NewStorage(db)
	log.Println("DB connection pool established")

	app := &application{
		config: cfg,
		store:  store,
	}

	log.Fatal(app.run(app.serverMount()))
}
