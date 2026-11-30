package users_transport_http

import (
	"context"
	"net/http"

	"github.com/BohdanNikolaychuk/backend-learn/internal/core/domain"
	core_http_server "github.com/BohdanNikolaychuk/backend-learn/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	userService UsersService
}

type UsersService interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
}

func NewUsersHTTPHandler(userService UsersService) *UsersHTTPHandler {
	return &UsersHTTPHandler{userService: userService}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
	}
}

// func (t *UserTransport) Create(w http.ResponseWriter, r *http.Request) {

// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		tools.WriteError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}

// 	user, err := t.service.Create(r.Context(), req)
// 	if err != nil {
// 		tools.WriteError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}

// 	resp := dto.CreateUserResponse{
// 		ID:        user.ID,
// 		Email:     user.Email,
// 		FullName:  user.FullName,
// 		Version:   user.Version,
// 		CreatedAt: user.CreatedAt,
// 		UpdatedAt: user.UpdatedAt,
// 	}

// 	tools.WriteJSON(w, http.StatusOK, resp)
// }

// func (t *UserTransport) GetByID(w http.ResponseWriter, r *http.Request) {
// 	id := r.PathValue("id")
// 	if id == "" {
// 		tools.WriteError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	user, err := t.service.GetByID(r.Context(), id)
// 	if err != nil {
// 		tools.WriteError(w, http.StatusNotFound, "user not found")
// 		return
// 	}

// 	resp := dto.CreateUserResponse{
// 		ID:        user.ID,
// 		Email:     user.Email,
// 		FullName:  user.FullName,
// 		Version:   user.Version,
// 		CreatedAt: user.CreatedAt,
// 		UpdatedAt: user.UpdatedAt,
// 	}
// 	tools.WriteJSON(w, http.StatusOK, resp)
// }

// func (t *UserTransport) DeleteByID(w http.ResponseWriter, r *http.Request) {
// 	id := r.PathValue("id")
// 	if id == "" {
// 		tools.WriteError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	_, err := t.service.DeleteByID(r.Context(), id)
// 	if err != nil {
// 		tools.WriteError(w, http.StatusNotFound, "user not found")
// 		return
// 	}

// 	w.WriteHeader(http.StatusNoContent)
// }

// func (t *UserTransport) Update(w http.ResponseWriter, r *http.Request) {
// 	id := r.PathValue("id")
// 	if id == "" {
// 		tools.WriteError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	var req dto.UpdateUserRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		tools.WriteError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}

// 	user, err := t.service.Update(r.Context(), id, req)
// 	if err != nil {
// 		tools.WriteError(w, http.StatusNotFound, "user not found")
// 		return
// 	}

// 	resp := dto.CreateUserResponse{
// 		ID:        user.ID,
// 		Email:     user.Email,
// 		FullName:  user.FullName,
// 		Version:   user.Version,
// 		CreatedAt: user.CreatedAt,
// 		UpdatedAt: user.UpdatedAt,
// 	}

// 	tools.WriteJSON(w, http.StatusOK, resp)
// }

// func (t *UserTransport) ChangePassword(w http.ResponseWriter, r *http.Request) {
// 	id := r.PathValue("id")

// 	if id == "" {
// 		tools.WriteError(w, http.StatusBadRequest, "invalid id")
// 		return
// 	}

// 	var req dto.ChangePasswordUserRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		tools.WriteError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}

// 	err := t.service.ChangePassword(r.Context(), id, req)

// 	if err != nil {
// 		tools.WriteError(w, http.StatusUnauthorized, err.Error())
// 		return
// 	}

// 	w.WriteHeader(http.StatusNoContent)

// }
