package http

import (
	"encoding/json"
	"net/http"

	"go-service/model/dto"
	"go-service/model/enum"
	"go-service/usecase"
	"go-service/utils"

	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	usecase *usecase.UserUsecase  // pointer هنا
}

var validate = validator.New()

func NewUserHandler(u *usecase.UserUsecase) *UserHandler {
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
	var userDTO dto.CreateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&userDTO); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.UserResponseDTO{
			Status:  "error",
			Message: "JSON غير صالح",
		})
		return
	}

	// ✅ Default values
	if userDTO.Sex == "" {
		userDTO.Sex = enum.Female
	}
	if userDTO.Status == "" {
		userDTO.Status = enum.Inactive
	}

	// Validate struct
	if err := validate.Struct(userDTO); err != nil {
		errs := err.(validator.ValidationErrors)
		messages := make(map[string]string)
		for _, e := range errs {
			key := e.Field() + "." + e.Tag()
			if msg, ok := utils.ValidationErrors[key]; ok {
				messages[e.Field()] = msg
			} else {
				messages[e.Field()] = e.Error()
			}
		}

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.UserResponseDTO{
			Status:  "error",
			Message: "خطأ في البيانات",
			Data:    messages,
		})
		return
	}

	// Create user
	user, err := h.usecase.CreateUser(userDTO)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.UserResponseDTO{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	// Success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dto.UserResponseDTO{
		Status:  "success",
		Message: "تم إنشاء المستخدم بنجاح",
		Data:    user,
	})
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
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.UserResponseDTO{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if len(users) == 0 {
		json.NewEncoder(w).Encode(dto.UserResponseDTO{
			Status:  "success",
			Message: "لا يوجد مستخدمين حتى الآن",
			Count:   0,
			Data:    []interface{}{},
		})
		return
	}

	json.NewEncoder(w).Encode(dto.UserResponseDTO{
		Status:  "success",
		Message: "تم جلب المستخدمين بنجاح",
		Count:   len(users),
		Data:    users,
	})
}
