package main

import (
	"blog/internal/store"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type createPostPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func validatePostPayload(p *createPostPayload) error {
	if strings.TrimSpace(p.Title) == "" {
		return errors.New("title is required")
	}
	if utf8.RuneCountInString(p.Title) > 100 {
		return errors.New("title exceeds max number of chars")
	}
	if strings.TrimSpace(p.Body) == "" {
		return errors.New("body is required")
	}
	if utf8.RuneCountInString(p.Body) > 1000 {
		return errors.New("body exceeds max number of chars")
	}
	return nil
}

func (app *application) createPostsHandler(w http.ResponseWriter, r *http.Request) {
	var payload createPostPayload
	err := readJSON(w, r, &payload)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := validatePostPayload(&payload); err != nil {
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

	if err := writeJSON(w, http.StatusCreated, post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
	}
}

func (app *application) getPostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("postId"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "invalid post id")
		return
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

	comments, err := app.store.Comments.GetByPostId(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	post.Comments = comments

	if err := writeJSON(w, http.StatusOK, post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
}
