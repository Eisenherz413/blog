package main

import (
	"errors"
	"unicode/utf8"
)

type createCommentPayload struct {
	Content string `json:"content"`
}

func validateCommentPayload(p *createCommentPayload) error {
	if utf8.RuneCountInString(p.Content) > 1000 {
		return errors.New("content exceeds max number of chars")
	}
	return nil
}
