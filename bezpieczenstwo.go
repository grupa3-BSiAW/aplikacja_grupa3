package main

import (
	"context"
	"crypto/subtle"
	"mime"
	"net/http"
	"strings"
)

const ciasteczkoCSRF = "csrf"

type kluczCSRF struct{}

func naglowki(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if c, err := r.Cookie(ciasteczkoCSRF); err == nil && len(c.Value) == 64 {
			token = c.Value
		} else {
			token = losowyToken()
			http.SetCookie(w, &http.Cookie{
				Name:     ciasteczkoCSRF,
				Value:    token,
				Path:     "/",
				Secure:   true,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			wyslany := r.Header.Get("X-CSRF-Token")
			typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if wyslany == "" && typ == "application/x-www-form-urlencoded" {
				wyslany = r.PostFormValue("csrf_token")
			}
			if subtle.ConstantTimeCompare([]byte(wyslany), []byte(token)) != 1 {
				http.Error(w, "Niepoprawny token CSRF", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), kluczCSRF{}, token)))
	})
}

func tokenCSRF(r *http.Request) string {
	token, _ := r.Context().Value(kluczCSRF{}).(string)
	return token
}
