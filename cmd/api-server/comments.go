package main

import (
	"blog/internal/store"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

type createCommentPayload struct {
	Content string `json:"content"`
}

func validateCommentPayload(p *createCommentPayload) error {
	if strings.TrimSpace(p.Content) == "" {
		return errors.New("content is required")
	}
	if utf8.RuneCountInString(p.Content) > 1000 {
		return errors.New("content exceeds max number of chars")
	}
	return nil
}

func (app *application) CreateCommentsHandler(w http.ResponseWriter, r *http.Request) {
	var payload createCommentPayload
	postId, err := strconv.ParseInt(r.PathValue("postId"), 10, 64)

	if err != nil {
		writeJSONError(w, http.StatusNotFound, "invalid post id")
		return
	}
	err = readJSON(w, r, &payload)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := validateCommentPayload(&payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	comment := &store.Comment{
		Content: payload.Content,
		PostId:  postId,
		UserId:  3,
	}
	err = app.store.Comments.Create(r.Context(), comment)
	var pgErr *pgconn.PgError
	if err != nil {
		switch {
		case errors.As(err, &pgErr) && pgErr.Code == "23503":
			switch {
			case pgErr.ConstraintName == "comments_post_id_fkey":
				writeJSONError(w, http.StatusNotFound, "post not found")
			case pgErr.ConstraintName == "comments_user_id_fkey":
				writeJSONError(w, http.StatusNotFound, "user not found")
			default:
				writeJSONError(w, http.StatusNotFound, err.Error())
			}
		default:
			writeJSONError(w, http.StatusInternalServerError, err.Error())
		}

		return
	}

	if err := writeJSON(w, http.StatusCreated, comment); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
	}
}
