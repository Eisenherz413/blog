package main

import (
	"blog/internal/store"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

type application struct {
	config config
	store  store.Storage
}

func (app *application) serverMount() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/users", app.getUsersHandler)
	mux.HandleFunc("GET /v1/health", app.healthCheckHandler)
	mux.Handle("GET /v1/posts/{postId}", app.postsContextMiddleware(http.HandlerFunc(app.getPostHandler)))
	mux.HandleFunc("POST v1/users/{id}/posts", app.createPostsHandler)
	mux.HandleFunc("POST /v1/posts", app.createPostsHandler)
	mux.HandleFunc("DELETE /v1/posts/{postId}", app.deletePostsHandler)
	mux.Handle("PATCH /v1/posts/{postId}", app.postsContextMiddleware(http.HandlerFunc(app.updatePostHandler)))

	mux.HandleFunc("GET /", app.defaultRouteHandler)

	return mux
}

func (app *application) run(mux *http.ServeMux) error {

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 10,
		ReadTimeout:  time.Second * 5,
		IdleTimeout:  time.Minute * 30,
	}
	log.Printf("server running at %s", app.config.addr)

	return srv.ListenAndServe()
}

var users = []User{}

func (a *application) defaultRouteHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Just index pbbly"))
}

func (a *application) getUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(users)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (a *application) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload User

	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	u := User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
	}

	users = append(users, u)
}
