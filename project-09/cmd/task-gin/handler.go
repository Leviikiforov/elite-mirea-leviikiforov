package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const requestLimit = 1 << 20

type createRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

func fail(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}
func positiveID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}
func validStatus(s string) bool  { return s == "new" || s == "done" }
func cleanTitle(s string) string { return strings.TrimSpace(s) }

func readJSON(c *gin.Context, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		fail(c, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, requestLimit)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			fail(c, http.StatusRequestEntityTooLarge, "request body is too large")
		} else {
			fail(c, http.StatusBadRequest, "invalid JSON")
		}
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		fail(c, http.StatusBadRequest, "request must contain one JSON object")
		return false
	}
	return true
}

func listTasks(store *taskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		if status != "" && !validStatus(status) {
			fail(c, http.StatusBadRequest, "invalid status")
			return
		}
		c.JSON(http.StatusOK, store.list(status))
	}
}
func getTask(store *taskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, http.StatusBadRequest, "invalid id")
			return
		}
		task, found := store.get(id)
		if !found {
			fail(c, http.StatusNotFound, "task not found")
			return
		}
		c.JSON(http.StatusOK, task)
	}
}
func createTask(store *taskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createRequest
		if !readJSON(c, &input) {
			return
		}
		title := cleanTitle(input.Title)
		if title == "" || input.Priority < 1 || input.Priority > 3 {
			fail(c, http.StatusBadRequest, "invalid task")
			return
		}
		task, err := store.add(title, input.Priority)
		if err != nil {
			fail(c, http.StatusBadRequest, errInvalidTask.Error())
			return
		}
		c.JSON(http.StatusCreated, task)
	}
}
