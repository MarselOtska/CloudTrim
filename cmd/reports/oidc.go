package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

type login struct {
	state, nonce, verifier, subject string
	until                           time.Time
}
type identity struct {
	mu       sync.Mutex
	sessions map[string]login
	grants   map[string]http.Handler
	host     string
	oauth    oauth2.Config
	verify   func(context.Context, string) (*oidc.IDToken, error)
}

const cookieName = "__Host-cloudtrim"

func (i *identity) issue(w http.ResponseWriter, l login) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	for k, v := range i.sessions {
		if time.Now().After(v.until) {
			delete(i.sessions, k)
		}
	}
	if len(i.sessions) >= 4096 {
		http.Error(w, "Session capacity reached", 503)
		return false
	}
	id := rand.Text()
	i.sessions[id] = l
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: id, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: l.until})
	return true
}
func (i *identity) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	if r.Host != i.host || r.TLS == nil {
		http.Error(w, "Invalid origin", 403)
		return
	}
	var l login
	if c, err := r.Cookie(cookieName); err == nil {
		i.mu.Lock()
		l = i.sessions[c.Value]
		if r.URL.Path == "/callback" || r.URL.Path == "/logout" || time.Now().After(l.until) {
			delete(i.sessions, c.Value)
		}
		i.mu.Unlock()
	}
	if r.URL.Path == "/logout" {
		http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", Secure: true, HttpOnly: true, MaxAge: -1})
		w.Header().Set("Clear-Site-Data", `"cache", "storage"`)
		w.Write([]byte("Signed out of CloudTrim. Close this window to end your review."))
		return
	}
	if r.URL.Path == "/callback" {
		if l.state == "" || time.Now().After(l.until) || r.URL.Query().Get("state") != l.state {
			http.Error(w, "Invalid login state", 403)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		token, err := i.oauth.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(l.verifier))
		if err != nil {
			http.Error(w, "Login failed", 403)
			return
		}
		raw, _ := token.Extra("id_token").(string)
		id, err := i.verify(ctx, raw)
		if err != nil || id.Nonce != l.nonce || i.grants[id.Subject] == nil {
			http.Error(w, "Access denied", 403)
			return
		}
		till := time.Now().Add(30 * time.Minute)
		if id.Expiry.Before(till) {
			till = id.Expiry
		}
		if i.issue(w, login{subject: id.Subject, until: till}) {
			http.Redirect(w, r, "/private.html", 303)
		}
		return
	}
	if target := i.grants[l.subject]; target != nil && time.Now().Before(l.until) {
		target.ServeHTTP(w, r)
		return
	}
	if r.URL.Path != "/" && r.URL.Path != "/private.html" {
		http.Error(w, "Sign in again", 401)
		return
	}
	pending := login{state: rand.Text(), nonce: rand.Text(), verifier: oauth2.GenerateVerifier(), until: time.Now().Add(5 * time.Minute)}
	if i.issue(w, pending) {
		http.Redirect(w, r, i.oauth.AuthCodeURL(pending.state, oidc.Nonce(pending.nonce), oauth2.S256ChallengeOption(pending.verifier)), 302)
	}
}
func hosted(pool *pgxpool.Pool) (http.Handler, error) {
	origin, issuer := os.Getenv("REPORT_ORIGIN"), os.Getenv("OIDC_ISSUER")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || origin != "https://"+u.Host || os.Getenv("OIDC_CLIENT_ID") == "" || os.Getenv("OIDC_CLIENT_SECRET") == "" {
		return nil, errors.New("invalid OIDC origin or client configuration")
	}
	providerURL, err := url.Parse(issuer)
	if err != nil || providerURL.Scheme != "https" || providerURL.Host == "" {
		return nil, errors.New("HTTPS issuer required")
	}
	var grants map[string][]string
	if json.Unmarshal([]byte(os.Getenv("REPORT_GRANTS")), &grants) != nil || len(grants) == 0 {
		return nil, errors.New("missing subject grants")
	}
	i := &identity{host: u.Host, sessions: map[string]login{}, grants: map[string]http.Handler{}}
	for subject, accounts := range grants {
		if subject == "" || len(accounts) == 0 || len(accounts) > 10 {
			return nil, errors.New("invalid grant")
		}
		for _, a := range accounts {
			if !regexp.MustCompile("^[0-9]{12}$").MatchString(a) {
				return nil, errors.New("invalid grant account")
			}
		}
		i.grants[subject] = routes(postgres(pool, accounts))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, errors.New("OIDC discovery failed")
	}
	i.oauth = oauth2.Config{ClientID: os.Getenv("OIDC_CLIENT_ID"), ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"), Endpoint: p.Endpoint(), RedirectURL: origin + "/callback", Scopes: []string{oidc.ScopeOpenID}}
	i.verify = p.Verifier(&oidc.Config{ClientID: i.oauth.ClientID}).Verify
	return i, nil
}
