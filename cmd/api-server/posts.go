package main

import (
	"blog/internal/store"
	"errors"
	"net/http"
	"strconv"
)

type createPostPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (app *application) createPostsHandler(w http.ResponseWriter, r *http.Request) {
	var payload createPostPayload
	err := readJSON(w, r, &payload)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	post := &store.Post{
		Title:  payload.Title,
		Body:   payload.Body,
		UserId: 3,
	}
	if err := app.store.Posts.Create(r.Context(), post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())

		return
	}

	if writeJSON(w, http.StatusCreated, post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return 
	}
}

func (app *application) getPostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("postId"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
	}

	post, err := app.store.Posts.GetById(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, err.Error())
		}
		return 
	}

	if writeJSON(w, http.StatusOK, post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return 
	}
}
