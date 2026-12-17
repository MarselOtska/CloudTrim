package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReview(t *testing.T) {
	path := t.TempDir() + "/review"
	h := service(path)
	request := func(method, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/review", strings.NewReader(body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d want %d", w.Code, want)
		}
		return w.Body.String()
	}
	request("PUT", `{"excluded":["bad"]}`, 400)
	request("PUT", `{"excluded":["vol-7b450"]}`, 200)
	request("PUT", `{"revision":0}`, http.StatusConflict)
	h = service(path)
	if !strings.Contains(request("GET", "", 200), "vol-7b450") {
		t.Fatal("lost review")
	}
}
