package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxJSONBody = 1 << 20

func newAPIRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { fail(c, 404, "route not found") })
	r.NoMethod(func(c *gin.Context) { fail(c, 405, "method not allowed") })
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	api := r.Group("/api/v1")
	api.GET("/projects", listProjects(db))
	api.GET("/tasks", listTasks(db))
	api.GET("/tasks/:id", getTask(db))
	api.POST("/tasks", createTask(db))
	api.PUT("/tasks/:id", updateTask(db))
	api.DELETE("/tasks/:id", deleteTask(db))
	return r
}

func fail(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}
func positiveID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}
func readJSON(c *gin.Context, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		fail(c, 415, "Content-Type must be application/json")
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			fail(c, 413, "request body is too large")
		} else {
			fail(c, 400, "invalid JSON")
		}
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		fail(c, 400, "request must contain one JSON object")
		return false
	}
	return true
}
func dbError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "record not found")
		return
	}
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		fail(c, 409, "referenced project does not exist")
		return
	}
	fail(c, 500, "database operation failed")
}
func listProjects(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		items := make([]Project, 0)
		if err := db.WithContext(c.Request.Context()).Order("id ASC").Find(&items).Error; err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, items)
	}
}
func listTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := db.WithContext(c.Request.Context()).Preload("Project").Order("id ASC")
		if status := c.Query("status"); status != "" {
			if !validStatus(status) {
				fail(c, 400, "invalid status")
				return
			}
			q = q.Where("status = ?", status)
		}
		if raw, exists := c.GetQuery("project_id"); exists {
			id, ok := positiveID(raw)
			if !ok {
				fail(c, 400, "invalid project_id")
				return
			}
			q = q.Where("project_id = ?", id)
		}
		items := make([]Task, 0)
		if err := q.Find(&items).Error; err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, items)
	}
}
func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}
		var item Task
		err := db.WithContext(c.Request.Context()).Preload("Project").First(&item, id).Error
		if err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, item)
	}
}
func createTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createRequest
		if !readJSON(c, &input) {
			return
		}
		input.Title = cleanTitle(input.Title)
		if input.ProjectID <= 0 || input.Title == "" || input.Priority < 1 || input.Priority > 3 {
			fail(c, 400, "invalid task")
			return
		}
		item := Task{ProjectID: input.ProjectID, Title: input.Title, Priority: input.Priority, Status: "new"}
		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			if err := tx.First(&item.Project, input.ProjectID).Error; err != nil {
				return err
			}
			return tx.Omit("Project").Create(&item).Error
		})
		if err != nil {
			dbError(c, err)
			return
		}
		c.JSON(201, item)
	}
}
func updateTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}
		var input updateRequest
		if !readJSON(c, &input) {
			return
		}
		input.Title = cleanTitle(input.Title)
		if input.Title == "" || !validStatus(input.Status) || input.Priority < 1 || input.Priority > 3 {
			fail(c, 400, "invalid task")
			return
		}
		var item Task
		err := db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&Task{}).Where("id = ?", id).Updates(map[string]any{"title": input.Title, "status": input.Status, "priority": input.Priority})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
			return tx.Preload("Project").First(&item, id).Error
		})
		if err != nil {
			dbError(c, err)
			return
		}
		c.JSON(200, item)
	}
}
func deleteTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}
		result := db.WithContext(c.Request.Context()).Delete(&Task{}, id)
		if result.Error != nil {
			dbError(c, result.Error)
			return
		}
		if result.RowsAffected == 0 {
			fail(c, 404, "record not found")
			return
		}
		c.Status(http.StatusNoContent)
	}
}
