package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func testRouter() *gin.Engine { gin.SetMode(gin.TestMode); return newRouter(newTaskStore()) }
func TestGinCreateListAndGet(t *testing.T) {
	r := testRouter()
	post := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"title":"Gin task","priority":2}`))
	post.Header.Set("Content-Type", "application/json")
	pw := httptest.NewRecorder()
	r.ServeHTTP(pw, post)
	if pw.Code != http.StatusCreated {
		t.Fatalf("POST=%d %s", pw.Code, pw.Body.String())
	}
	get := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	gw := httptest.NewRecorder()
	r.ServeHTTP(gw, get)
	if gw.Code != http.StatusOK || !strings.Contains(gw.Body.String(), "Gin task") {
		t.Fatalf("GET=%d %s", gw.Code, gw.Body.String())
	}
	one := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/1", nil)
	ow := httptest.NewRecorder()
	r.ServeHTTP(ow, one)
	if ow.Code != http.StatusOK {
		t.Fatalf("GET id=%d", ow.Code)
	}
}
func TestGinValidation(t *testing.T) {
	cases := []struct {
		name, body, contentType, path string
		want                          int
	}{
		{"bad json", "{", "application/json", "/api/v1/tasks", 400},
		{"empty title", `{"title":"  ","priority":1}`, "application/json", "/api/v1/tasks", 400},
		{"priority range", `{"title":"x","priority":4}`, "application/json", "/api/v1/tasks", 400},
		{"unknown field", `{"title":"x","priority":1,"id":8}`, "application/json", "/api/v1/tasks", 400},
		{"wrong type", "{}", "text/plain", "/api/v1/tasks", 415},
		{"invalid id", "", "", "/api/v1/tasks/abc", 400},
		{"missing task", "", "", "/api/v1/tasks/99", 404},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := testRouter()
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			if tc.path != "/api/v1/tasks" {
				req = httptest.NewRequest(http.MethodGet, tc.path, nil)
			}
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}
