package main

import (
	"blog/internal/store"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type postKey string

var postCtx postKey = "post"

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
	post := getPostFromContext(r)
	comments, err := app.store.Comments.GetByPostId(r.Context(), post.ID)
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

func (app *application) deletePostsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("postId"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "invalid post id")
		return
	}
	err = app.store.Posts.Delete(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeJSONError(w, http.StatusNotFound, err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type updatePayload struct {
	Title *string `json:"title"`
	Body  *string `json:"body"`
}

func validateUpdatePayload(p *updatePayload) error {
	if p.Title != nil {
		if strings.TrimSpace(*p.Title) == "" {
			return errors.New("title cannot be empty")
		}
		if utf8.RuneCountInString(*p.Title) > 100 {
			return errors.New("title exceeds max number of chars")
		}
	}
	if p.Body != nil {
		if strings.TrimSpace(*p.Body) == "" {
			return errors.New("body cannot be empty")
		}
		if utf8.RuneCountInString(*p.Body) > 1000 {
			return errors.New("body exceeds max number of chars")
		}
	}
	return nil
}

func (app *application) updatePostHandler(w http.ResponseWriter, r *http.Request) {
	post := getPostFromContext(r)
	var payload updatePayload

	err := readJSON(w, r, &payload)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if payload.Title != nil {
		post.Title = *payload.Title
	}

	if payload.Body != nil {
		post.Body = *payload.Body
	}

	if err := validateUpdatePayload(&payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := app.store.Posts.Update(r.Context(), post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := writeJSON(w, http.StatusOK, post); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
	}
}

func (app *application) postsContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("postId"), 10, 64)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "invalid post id")
			return
		}
		ctx := r.Context()
		post, err := app.store.Posts.GetById(ctx, id)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				writeJSONError(w, http.StatusNotFound, err.Error())
			default:
				writeJSONError(w, http.StatusInternalServerError, err.Error())
			}
			return
		}
		ctx = context.WithValue(ctx, postCtx, post)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getPostFromContext(r *http.Request) *store.Post {
	post, _ := r.Context().Value(postCtx).(*store.Post)
	return post
}
