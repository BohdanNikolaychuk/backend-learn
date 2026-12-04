package auth_transport_http

import (
	"net/http"

	core_logger "github.com/BohdanNikolaychuk/backend-learn/internal/core/logger"
	core_http_request "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/request"
	core_http_response "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/response"
)

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHTTPHandler) Logout(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	log.Debug("invoke Logout handler")

	var request LogoutRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	if err := h.authService.Logout(ctx, request.RefreshToken); err != nil {
		responseHandler.ErrorResponse(err, "failed to logout")
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}
