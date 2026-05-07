package api

import (
	"net/http"
	"strings"
)

func RequireToken(tok string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") && strings.TrimPrefix(auth, "Bearer ") == tok {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Query().Get("token") == tok {
			next.ServeHTTP(w, r)
			return
		}
		http.Error(w, "unauthorised", http.StatusUnauthorized)
	})
}
