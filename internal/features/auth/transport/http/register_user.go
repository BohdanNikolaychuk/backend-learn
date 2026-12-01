package auth_transport_http

import (
	"net/http"
	"time"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_logger "github.com/BohdanNikolaychuk/backend-learn/internal/core/logger"
	core_http_request "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/request"
	core_http_response "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/response"
)

type RegisterUserRequest struct {
	Email    string `json:"email"     validate:"required,email,max=255"`
	Password string `json:"password"  validate:"required,min=8,max=72"`
	FullName string `json:"full_name" validate:"required,min=3,max=100"`
}

type RegisterUserResponse struct {
	ID        string    `json:"id"`
	Version   int       `json:"version"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (h *AuthHTTPHandler) RegisterUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	log.Debug(
		"invoke RegisterUser handler",
	)

	var request RegisterUserRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userDomain, err := domainFromDTO(request)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to build user domain")
		return
	}

	userDomain, err = h.authService.RegisterUser(ctx, userDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	response := dtoFromDomain(userDomain)

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto RegisterUserRequest) (domain.User, error) {
	return domain.NewUserUninitialized(dto.Email, dto.Password, dto.FullName)
}

func dtoFromDomain(user domain.User) RegisterUserResponse {
	return RegisterUserResponse{
		ID:        user.ID,
		Version:   user.Version,
		Email:     user.Email,
		FullName:  user.FullName,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
