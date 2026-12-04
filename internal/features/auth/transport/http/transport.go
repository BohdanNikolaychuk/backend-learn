package auth_transport_http

import (
	"context"
	"net/http"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_http_server "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/server"
)

type AuthHTTPHandler struct {
	authService AuthService
}

type AuthService interface {
	RegisterUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	LoginUser(
		ctx context.Context,
		email string,
		password string,
	) (domain.Tokens, error)

	RefreshTokens(
		ctx context.Context,
		rawRefresh string,
	) (domain.Tokens, error)

	Logout(
		ctx context.Context,
		rawRefresh string,
	) error
}

func NewAuthHTTPHandler(authService AuthService) *AuthHTTPHandler {
	return &AuthHTTPHandler{authService: authService}
}

func (h *AuthHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/register",
			Handler: h.RegisterUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: h.LoginUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/refresh",
			Handler: h.RefreshToken,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/logout",
			Handler: h.Logout,
		},
	}
}
