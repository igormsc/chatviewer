package main

import (
	"time"
)

type Fragment struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type Message struct {
	Files      []interface{} `json:"files"`
	Model      string        `json:"model"`
	InsertedAt time.Time     `json:"inserted_at"`
	Fragments  []Fragment    `json:"fragments"`
}

type Node struct {
	ID       string   `json:"id"`
	Parent   *string  `json:"parent"`
	Children []string `json:"children"`
	Message  *Message `json:"message"`
}

type Conversation struct {
	ID                 string              `json:"id"`
	Title              string              `json:"title"`
	InsertedAt         time.Time           `json:"inserted_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	Mapping            map[string]Node     `json:"mapping"`
	LinearizedMessages []LinearizedMessage `json:"-"`
	FilePath           string              `json:"-"`
}

type LinearizedMessage struct {
	Role      string
	Model     string
	Timestamp time.Time
	Fragments []Fragment
}
