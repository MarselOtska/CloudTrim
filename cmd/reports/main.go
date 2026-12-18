// Command reports serves private, account-scoped snapshots on loopback.
package main

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type snapshot struct {
	Account string
	Report  json.RawMessage
}
type reader func(context.Context) ([]snapshot, error)

func postgres(pool *pgxpool.Pool, accounts []string) reader {
	return func(ctx context.Context) ([]snapshot, error) {
		rows, err := pool.Query(ctx, `SELECT a.id,s.report FROM unnest($1::text[]) a(id)
 CROSS JOIN LATERAL (SELECT report FROM cloudtrim_scans WHERE account_id=a.id ORDER BY observed_at DESC, scan_id DESC LIMIT 20) s`, accounts)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []snapshot{}
		for rows.Next() {
			var s snapshot
			if err := rows.Scan(&s.Account, &s.Report); err != nil {
				return nil, err
			}
			out = append(out, s)
		}
		return out, rows.Err()
	}
}
func routes(read reader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/snapshots", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		data, err := read(ctx)
		if err != nil {
			http.Error(w, "Reports unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/private.html", http.StatusFound) })
	mux.HandleFunc("GET /private.html", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "dist/reports.html") })
	for _, file := range []string{"billing.js", "reports.js", "style.css", "reports.css", "logo.svg", "dm.woff2", "mono.woff2", "display.woff2"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "dist/"+file) })
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}
func handler(password string, read reader) http.Handler {
	mux := routes(read)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:8418" && r.Host != "localhost:8418" {
			http.Error(w, "Invalid host", 403)
			return
		}
		name, key, ok := r.BasicAuth()
		if !ok || name != "reviewer" || len(password) < 24 || subtle.ConstantTimeCompare([]byte(key), []byte(password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="CloudTrim private reports"`)
			http.Error(w, "Authentication required", 401)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func serve() error {
	password := os.Getenv("REPORT_PASSWORD")
	remote := os.Getenv("OIDC_ISSUER") != ""
	accounts := strings.Split(os.Getenv("REPORT_ACCOUNTS"), ",")
	if (!remote && (len(password) < 24 || len(accounts) > 10)) || os.Getenv("REPORT_DATABASE_URL") == "" {
		return errors.New("set REPORT_PASSWORD (24+ characters), REPORT_DATABASE_URL and REPORT_ACCOUNTS")
	}
	if remote {
		accounts = nil
	}
	for _, id := range accounts {
		if !regexp.MustCompile("^[0-9]{12}$").MatchString(id) {
			return errors.New("invalid account allowlist")
		}
	}
	config, err := pgxpool.ParseConfig(os.Getenv("REPORT_DATABASE_URL"))
	if err != nil {
		return errors.New("invalid database configuration")
	}
	c := config.ConnConfig
	if !strings.HasPrefix(c.Host, "/") && (c.TLSConfig == nil || c.TLSConfig.InsecureSkipVerify || len(c.Fallbacks) > 0) {
		return errors.New("use a Unix socket or verified TLS")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return errors.New("database setup failed")
	}
	defer pool.Close()
	server := http.Server{Addr: "127.0.0.1:8418", Handler: handler(password, postgres(pool, accounts)), ReadTimeout: 5 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	if remote {
		h, err := hosted(pool)
		if err != nil {
			return err
		}
		server.Handler = h
		server.Addr = ":8443"
		server.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
		return server.ListenAndServeTLS(os.Getenv("REPORT_CERT"), os.Getenv("REPORT_KEY"))
	}
	return server.ListenAndServe()
}
func main() { log.Fatal(serve()) }
