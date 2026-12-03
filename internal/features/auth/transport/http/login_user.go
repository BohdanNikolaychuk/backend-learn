package auth_transport_http

import (
	"net/http"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_logger "github.com/BohdanNikolaychuk/backend-learn/internal/core/logger"
	core_http_request "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/request"
	core_http_response "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/response"
)

type LoginUserRequest struct {
	Email    string `json:"email"     validate:"required,email,max=255"`
	Password string `json:"password"  validate:"required,max=72"`
}

type LoginUserResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHTTPHandler) LoginUser(rw http.ResponseWriter, r *http.Request) {

	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	log.Debug(
		"invoke LoginUser handler",
	)

	var request LoginUserRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	tokens, err := h.authService.LoginUser(ctx, request.Email, request.Password)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to login")
		return
	}

	responseHandler.JSONResponse(dtoFromTokens(tokens), http.StatusOK)
}

func dtoFromTokens(tokens domain.Tokens) LoginUserResponse {
	return LoginUserResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}
}
