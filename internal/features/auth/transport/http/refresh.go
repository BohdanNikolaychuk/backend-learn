package auth_transport_http

import (
	"net/http"

	core_logger "github.com/BohdanNikolaychuk/backend-learn/internal/core/logger"
	core_http_request "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/request"
	core_http_response "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/response"
)

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHTTPHandler) RefreshToken(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	log.Debug("invoke RefreshToken handler")

	var request RefreshTokenRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	tokens, err := h.authService.RefreshTokens(ctx, request.RefreshToken)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to refresh tokens")
		return
	}

	responseHandler.JSONResponse(dtoFromTokens(tokens), http.StatusOK)
}
