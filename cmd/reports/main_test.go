package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestAccess(t *testing.T) {
	const key = "fixture-fixture-fixture-fixture"
	calls := 0
	h := handler(key, func(context.Context) ([]snapshot, error) { calls++; return nil, errors.New("secret") })
	for _, s := range []struct {
		host, key string
		status    int
	}{{"elsewhere", key, 403}, {"localhost:8418", "wrong", 401}, {"localhost:8418", key, 503}} {
		r := httptest.NewRequest("GET", "http://"+s.host+"/api/v1/snapshots?account=other", nil)
		r.SetBasicAuth("reviewer", s.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != s.status || w.Body.String() == "secret\n" {
			t.Fatal(w.Code)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
