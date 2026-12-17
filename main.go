package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Review struct {
	Revision int      `json:"revision"`
	Excluded []string `json:"excluded"`
}

func service(path string) http.Handler {
	var mu sync.Mutex
	var current Review
	data, err := os.ReadFile(path)
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if err := json.Unmarshal([]byte(line), &current); err != nil {
				panic(err)
			}
		}
	} else if !os.IsNotExist(err) {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/review", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case "PUT":
			var next Review
			body, err := readReview(w, r, &next)
			if err != nil || !body {
				http.Error(w, "invalid review", 400)
				return
			}
			if next.Revision != current.Revision {
				http.Error(w, "conflict", 409)
				return
			}
			next.Revision++
			b, _ := json.Marshal(next)
			if err := os.WriteFile(path+".tmp", append(data, append(b, '\n')...), 0600); err != nil || os.Rename(path+".tmp", path) != nil {
				http.Error(w, "write failed", 500)
				return
			}
			data = append(data, append(b, '\n')...)
			current = next
		case "GET":
		default:
			http.Error(w, "method", 405)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(current)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile("dist/index.html")
		if err != nil {
			http.Error(w, "run pnpm build", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(strings.Replace(string(b), "<head>", `<head><meta name="service" content="local">`, 1)))
	})
	mux.Handle("/", http.FileServer(http.Dir("dist")))
	return http.NewCrossOriginProtection().Handler(mux)
}
func readReview(w http.ResponseWriter, r *http.Request, next *Review) (bool, error) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(next); err != nil {
		return false, err
	}
	seen := map[string]bool{}
	for _, id := range next.Excluded {
		if seen[id] || (id != "vol-0f218" && id != "vol-7b450" && id != "vol-1d903") {
			return false, nil
		}
		seen[id] = true
	}
	return true, nil
}
func main() {
	s := http.Server{Addr: "127.0.0.1:8417", Handler: service("review.db"), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(s.ListenAndServe())
}
