package middleware

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func AuthZRoles(allowed ...string) func(http.Handler) http.Handler {
	set := map[string]struct{}{}
	for _, a := range allowed {
		set[a] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, _ := r.Context().Value(CtxClaimsKey).(map[string]any) // правка: ключ из authn.go
			role, _ := claims["role"].(string)
			if _, ok := set[role]; !ok {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// добавлено: ABAC — {id} в URL должен совпадать с sub из токена (админу — всё)
func ABACSelfOrAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := r.Context().Value(CtxClaimsKey).(map[string]any)
		role, _ := claims["role"].(string)
		if role == "admin" {
			next.ServeHTTP(w, r)
			return
		}
		id := chi.URLParam(r, "id")
		sub := fmt.Sprintf("%v", claims["sub"])
		if id != sub {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
