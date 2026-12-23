package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Validator interface {
	Sign(userID int64, email, role string) (string, error)
	SignRefresh(userID int64, email, role string) (string, error)
	Parse(tokenStr string) (jwt.MapClaims, error)
	ParseRefresh(tokenStr string) (jwt.MapClaims, error)
}

type HS256 struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewHS256(secret []byte, accessTTL, refreshTTL time.Duration) *HS256 {
	return &HS256{secret: secret, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (h *HS256) sign(userID int64, email, role, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"role":  role,
		"typ":   typ,
		"iat":   now.Unix(),
		"exp":   now.Add(ttl).Unix(),
		"iss":   "pz10-auth",
		"aud":   "pz10-clients",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(h.secret)
}

func (h *HS256) Sign(userID int64, email, role string) (string, error) {
	return h.sign(userID, email, role, "access", h.accessTTL)
}

func (h *HS256) SignRefresh(userID int64, email, role string) (string, error) {
	return h.sign(userID, email, role, "refresh", h.refreshTTL)
}

func (h *HS256) parse(tokenStr, typ string) (jwt.MapClaims, error) {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) { return h.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithAudience("pz10-clients"),
		jwt.WithIssuer("pz10-auth"),
	)
	if err != nil || !t.Valid {
		return nil, err
	}
	claims := t.Claims.(jwt.MapClaims)
	if got, _ := claims["typ"].(string); got != typ {
		return nil, errors.New("wrong token type")
	}
	return claims, nil
}

func (h *HS256) Parse(tokenStr string) (jwt.MapClaims, error) {
	return h.parse(tokenStr, "access")
}

func (h *HS256) ParseRefresh(tokenStr string) (jwt.MapClaims, error) {
	return h.parse(tokenStr, "refresh")
}
