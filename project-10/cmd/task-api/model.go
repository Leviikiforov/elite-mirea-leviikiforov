package main

import (
	"strings"
	"time"
)

type Project struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	ProjectID int64     `json:"project_id"`
	Project   Project   `json:"project" gorm:"foreignKey:ProjectID;references:ID"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Priority  int16     `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}

type createRequest struct {
	ProjectID int64  `json:"project_id"`
	Title     string `json:"title"`
	Priority  int16  `json:"priority"`
}
type updateRequest struct {
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int16  `json:"priority"`
}

func cleanTitle(s string) string { return strings.TrimSpace(s) }
func validStatus(s string) bool  { return s == "new" || s == "done" }
