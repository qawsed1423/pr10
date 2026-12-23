package core

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	gjwt "github.com/golang-jwt/jwt/v5"

	"example.com/pr10/internal/http/middleware"
	"example.com/pr10/internal/repo"

)

type RepoUser struct {
	ID    int64
	Email string
	Role  string
}

type userRepo interface {
	CheckPassword(email, pass string) (repo.UserRecord, error)
}


type jwtSigner interface {
	Sign(userID int64, email, role string) (string, error)
	SignRefresh(userID int64, email, role string) (string, error)
	ParseRefresh(tokenStr string) (gjwt.MapClaims, error)
}

type RefreshBlacklist struct {
	mu      sync.Mutex
	revoked map[string]int64 // token -> exp (unix)
}

func NewRefreshBlacklist() *RefreshBlacklist {
	return &RefreshBlacklist{revoked: map[string]int64{}}
}

func (b *RefreshBlacklist) Add(token string, exp int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for t, e := range b.revoked { // чистим просроченные
		if e < timeNow() {
			delete(b.revoked, t)
		}
	}
	b.revoked[token] = exp
}

func (b *RefreshBlacklist) Has(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	exp, ok := b.revoked[token]
	return ok && exp >= timeNow()
}

type Service struct {
	repo      userRepo
	jwt       jwtSigner
	blacklist *RefreshBlacklist
}

func NewService(r userRepo, j jwtSigner, bl *RefreshBlacklist) *Service {
	return &Service{repo: r, jwt: j, blacklist: bl}
}

func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		httpError(w, 400, "invalid_credentials")
		return
	}

	u, err := s.repo.CheckPassword(in.Email, in.Password)
	if err != nil {
		httpError(w, 401, "unauthorized")
		return
	}

	tok, err := s.jwt.Sign(u.ID, u.Email, u.Role)
	if err != nil {
		httpError(w, 500, "token_error")
		return
	}
	refresh, err := s.jwt.SignRefresh(u.ID, u.Email, u.Role) // добавлено
	if err != nil {
		httpError(w, 500, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": tok, "refresh": refresh})
}

// добавлено: обновление пары токенов по refresh
func (s *Service) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var in struct{ Refresh string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Refresh == "" {
		httpError(w, 400, "invalid_request")
		return
	}
	if s.blacklist.Has(in.Refresh) {
		httpError(w, 401, "refresh_revoked")
		return
	}

	claims, err := s.jwt.ParseRefresh(in.Refresh)
	if err != nil {
		httpError(w, 401, "invalid_refresh")
		return
	}

	sub := int64(claims["sub"].(float64))
	email, _ := claims["email"].(string)
	role, _ := claims["role"].(string)
	if exp, ok := claims["exp"].(float64); ok {
		s.blacklist.Add(in.Refresh, int64(exp)) // старый refresh отозван
	}

	tok, err := s.jwt.Sign(sub, email, role)
	if err != nil {
		httpError(w, 500, "token_error")
		return
	}
	refresh, err := s.jwt.SignRefresh(sub, email, role)
	if err != nil {
		httpError(w, 500, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": tok, "refresh": refresh})
}

func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	// клеймы положим в контекст в AuthN-мидлваре
	claims := r.Context().Value(middleware.CtxClaimsKey).(map[string]any) // правка: ключ из middleware
	jsonOK(w, map[string]any{
		"id": claims["sub"], "email": claims["email"], "role": claims["role"],
	})
}

func (s *Service) AdminStats(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"users": 2, "version": "1.0"})
}

// добавлено: моковые данные /api/v1/users/{id} (само правило ABAC — в middleware)
func (s *Service) UserData(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	jsonOK(w, map[string]any{"id": id, "name": "mock-user-" + idStr})
}

func timeNow() int64 { return time.Now().Unix() }

