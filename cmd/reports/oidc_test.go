package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func TestHostedSession(t *testing.T) {
	var challenge string
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != challenge {
			t.Error("wrong PKCE verifier")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"fake","id_token":"fixture","token_type":"bearer"}`))
	}))
	defer endpoint.Close()
	claims := oidc.IDToken{Subject: "alice", Expiry: time.Now().Add(time.Hour)}
	auth := &identity{host: "review.example", sessions: map[string]login{}, grants: map[string]http.Handler{"alice": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("alice-only")) })}, oauth: oauth2.Config{ClientID: "example", Endpoint: oauth2.Endpoint{AuthURL: "https://issuer.example/login", TokenURL: endpoint.URL}}, verify: func(ctx context.Context, token string) (*oidc.IDToken, error) {
		if token != "fixture" {
			t.Fatal("missing token")
		}
		return &claims, nil
	}}
	request := func(path string, c *http.Cookie, status int) *http.Response {
		t.Helper()
		r := httptest.NewRequest("GET", "https://review.example"+path, nil)
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		auth.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s got %d expected %d", path, w.Code, status)
		}
		return w.Result()
	}
	request("/api/v1/snapshots", nil, 401)
	for _, subject := range []string{"unknown", "wrong-nonce", "alice"} {
		start := request("/", nil, 302)
		u, _ := url.Parse(start.Header.Get("Location"))
		q := u.Query()
		challenge = q.Get("code_challenge")
		claims.Nonce = q.Get("nonce")
		claims.Subject = subject
		if subject == "wrong-nonce" {
			claims.Subject = "alice"
			claims.Nonce = "wrong"
		}
		pending := start.Cookies()[0]
		if !pending.Secure || !pending.HttpOnly || challenge == "" || q.Get("state") == "" {
			t.Fatal("unsafe login")
		}
		callback := "/callback?code=example&state=" + q.Get("state")
		if subject != "alice" {
			request(callback, pending, 403)
			continue
		}
		session := request(callback, pending, 303).Cookies()[0]
		request(callback, pending, 403)
		request("/api/v1/snapshots", session, 200)
		request("/logout", session, 200)
		request("/api/v1/snapshots", session, 401)
	}
}
