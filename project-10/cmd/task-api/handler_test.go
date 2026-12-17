package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPositiveID(t *testing.T) {
	good, ok := positiveID("42")
	if !ok || good != 42 {
		t.Fatalf("positiveID(42) = %d, %v", good, ok)
	}
	for _, raw := range []string{"", "0", "-1", "abc", "1.5"} {
		if _, ok := positiveID(raw); ok {
			t.Errorf("positiveID(%q) unexpectedly succeeded", raw)
		}
	}
}

func TestValidStatus(t *testing.T) {
	if !validStatus("new") || !validStatus("done") {
		t.Fatal("expected new and done to be valid")
	}
	if validStatus("blocked") || validStatus("") {
		t.Fatal("unexpected valid status")
	}
}

func TestReadJSONRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{"title":"x","priority":2,"id":9}`))
	c.Request.Header.Set("Content-Type", "application/json")
	var input createRequest
	if readJSON(c, &input) {
		t.Fatal("readJSON accepted an unknown field")
	}
	if c.Writer.Status() != 400 {
		t.Fatalf("status=%d, want=400", c.Writer.Status())
	}
}
