package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"example.com/pr10/internal/core"
	"example.com/pr10/internal/http/middleware"
	"example.com/pr10/internal/platform/config"
	"example.com/pr10/internal/platform/jwt"
	"example.com/pr10/internal/repo"
)

func Build(cfg config.Config) http.Handler {
	r := chi.NewRouter()

	// DI
	userRepo := repo.NewUserMem()          // храним заранее захэшированных юзеров (email, bcrypt)
	blacklist := core.NewRefreshBlacklist() // добавлено: blacklist refresh-токенов
	jwtv := jwt.NewHS256(cfg.JWTSecret, cfg.JWTTTL, cfg.RefreshTTL) // правка: два TTL
	svc := core.NewService(userRepo, jwtv, blacklist)               // правка: третий аргумент

	// Публичные маршруты
	r.Post("/api/v1/login", svc.LoginHandler)     // выдаёт JWT по email+password
	r.Post("/api/v1/refresh", svc.RefreshHandler) // добавлено: обновление пары токенов

	// Защищённые маршруты
	r.Group(func(priv chi.Router) {
		priv.Use(middleware.AuthN(jwtv))                 // аутентификация JWT
		priv.Use(middleware.AuthZRoles("admin", "user")) // базовая RBAC
		priv.Get("/api/v1/me", svc.MeHandler)            // вернёт профиль из токена
	})

	// Пример только для админов
	r.Group(func(admin chi.Router) {
		admin.Use(middleware.AuthN(jwtv))
		admin.Use(middleware.AuthZRoles("admin"))
		admin.Get("/api/v1/admin/stats", svc.AdminStats)
	})

	// добавлено: ABAC — user видит только свой {id}, admin — любой
	r.Group(func(usr chi.Router) {
		usr.Use(middleware.AuthN(jwtv))
		usr.Use(middleware.ABACSelfOrAdmin)
		usr.Get("/api/v1/users/{id}", svc.UserData)
	})

	return r
}
