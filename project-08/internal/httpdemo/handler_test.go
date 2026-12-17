package httpdemo

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	h := NewHandler(NewStore())
	r := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}

func TestCreateAndListTasks(t *testing.T) {
	h := NewHandler(NewStore())
	post := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"  Learn Go  ","priority":2}`))
	post.Header.Set("Content-Type", "application/json")
	pw := httptest.NewRecorder()
	h.ServeHTTP(pw, post)
	if pw.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body=%s", pw.Code, pw.Body.String())
	}
	get := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	gw := httptest.NewRecorder()
	h.ServeHTTP(gw, get)
	if gw.Code != http.StatusOK || !strings.Contains(gw.Body.String(), `"title":"Learn Go"`) {
		t.Fatalf("unexpected GET: %d %s", gw.Code, gw.Body.String())
	}
}

func TestCreateRejectsInvalidRequests(t *testing.T) {
	cases := []struct {
		name, contentType, body string
		want                    int
	}{
		{"bad content type", "text/plain", `{}`, http.StatusUnsupportedMediaType},
		{"bad json", "application/json", `{`, http.StatusBadRequest},
		{"unknown field", "application/json", `{"title":"x","priority":1,"id":7}`, http.StatusBadRequest},
		{"empty title", "application/json", `{"title":"   ","priority":1}`, http.StatusBadRequest},
		{"bad priority", "application/json", `{"title":"x","priority":4}`, http.StatusBadRequest},
		{"multiple values", "application/json", `{"title":"x","priority":1} {}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(NewStore())
			r := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", tc.contentType)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d, want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}
