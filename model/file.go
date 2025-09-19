package model

import "time"

type FileType string
const (
	FileImage FileType = "IMAGE"
	FilePDF   FileType = "PDF"
)

type File struct {
	ID        string    `db:"id"`
	Name      string    `db:"name"`
	URL       string    `db:"url"`
	TaskID    *string   `db:"taskId"`
	Type      FileType  `db:"type"`
	CreatedAt time.Time `db:"createdAt"`
}