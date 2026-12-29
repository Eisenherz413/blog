package main

import (
	"blog/internal/store"
	"net/http"
	"strconv"
)

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (app *application) getUsersHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("userId"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "invalid post id")
		return
	}
	user, err := app.store.Users.GetById(r.Context(), id)
	if err != nil {
		switch err {
		case store.ErrNotFound:
			writeJSONError(w, http.StatusNotFound, "user not found")
		default:
			writeJSONError(w, http.StatusInternalServerError, err.Error())
		}
	}

	if err := writeJSON(w, http.StatusOK, user); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
}
