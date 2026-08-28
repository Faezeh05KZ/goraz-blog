package models

import "time"

type User struct {
	ID           int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}


type Board struct {
	ID             int
	Title          string
	Content        string
	ImagePath      string 
	AuthorID       int
	AuthorUsername string
	PrivacyStatus  string 
	CreatedAt      time.Time
}


func (b Board) IsPrivate() bool {
	return b.PrivacyStatus == "private"
}

func (b Board) HasImage() bool {
	return b.ImagePath != ""
}


type Comment struct {
	ID             int
	BoardID        int
	AuthorID       int
	AuthorUsername string
	Content        string
	CreatedAt      time.Time
}
