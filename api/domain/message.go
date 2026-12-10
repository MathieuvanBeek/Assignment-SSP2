package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidMessage = errors.New("author and body are required")

type Message struct {
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

func NewMessage(author, body string) (Message, error) {
	author = strings.TrimSpace(author)
	body = strings.TrimSpace(body)
	if author == "" || body == "" {
		return Message{}, ErrInvalidMessage
	}
	return Message{Author: author, Body: body, CreatedAt: time.Now().UTC()}, nil
}
