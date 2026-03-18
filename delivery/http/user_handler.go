package http

import (
	"encoding/json"
	"net/http"

	"go-service/model"
	"go-service/usecase"
	"go-service/utils"

	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	usecase usecase.UserUsecase
}

var validate = validator.New()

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
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: "JSON غير صالح",
		})
		return
	}

	if err := validate.Struct(user); err != nil {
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
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: "خطأ في البيانات",
			Data:    messages,
		})
		return
	}

	if err := h.usecase.CreateUser(user); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(model.Response{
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
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if len(users) == 0 {
		// جدول فارغ
		json.NewEncoder(w).Encode(model.Response{
			Status:  "success",
			Message: "لا يوجد مستخدمين حتى الآن",
			Count:   0,
			Data:    []interface{}{},
		})
		return
	}

	// جدول يحتوي بيانات
	json.NewEncoder(w).Encode(model.Response{
		Status:  "success",
		Message: "تم جلب المستخدمين بنجاح",
		Count:   len(users),
		Data:    users,
	})
}
