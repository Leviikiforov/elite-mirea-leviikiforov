package main

import (
	"errors"
	"strings"
	"sync"
)

var errInvalidTask = errors.New("invalid task")

type Task struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

type taskStore struct {
	mu     sync.RWMutex
	nextID int64
	items  []Task
}

func newTaskStore() *taskStore { return &taskStore{nextID: 1, items: make([]Task, 0)} }
func (s *taskStore) list(status string) []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Task, 0)
	for _, t := range s.items {
		if status == "" || t.Status == status {
			out = append(out, t)
		}
	}
	return out
}
func (s *taskStore) get(id int64) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.items {
		if t.ID == id {
			return t, true
		}
	}
	return Task{}, false
}
func (s *taskStore) add(title string, priority int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" || priority < 1 || priority > 3 {
		return Task{}, errInvalidTask
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{ID: s.nextID, Title: title, Status: "new", Priority: priority}
	s.nextID++
	s.items = append(s.items, t)
	return t, nil
}
