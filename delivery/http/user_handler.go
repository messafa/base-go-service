package http

import (
	"encoding/json"
	"net/http"

	"go-service/model"
	"go-service/usecase"
)

type UserHandler struct {
	usecase usecase.UserUsecase
}

func NewUserHandler(u usecase.UserUsecase) *UserHandler {
	return &UserHandler{usecase: u}
}

// @Summary Create a new user
// @Description Create a user with name and email
// @Tags users
// @Accept  json
// @Produce  json
// @Param user body model.User true "User info"
// @Success 201 {object} model.User
// @Failure 500 {string} string "Internal error"
// @Router /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user model.User
	json.NewDecoder(r.Body).Decode(&user)

	err := h.usecase.CreateUser(user)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// @Summary Get all users
// @Description Retrieve all users
// @Tags users
// @Produce  json
// @Success 200 {array} model.User
// @Failure 500 {string} string "Internal error"
// @Router /users [get]
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.usecase.GetUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(users)
}