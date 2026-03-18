package usecase

import (
	"go-service/model"
	"go-service/model/dto"
	"go-service/repository"
)

// UserUsecase struct
type UserUsecase struct {
	repo repository.UserRepository
}

// NewUserUsecase
func NewUserUsecase(repo repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: repo}
}

// CreateUser ينشئ مستخدم جديد ويرجع (User, error)
func (u *UserUsecase) CreateUser(userDTO dto.CreateUserDTO) (model.User, error) {
	// تحويل DTO إلى Model
	user := model.User{
	Name:     userDTO.Name,
	Email:    userDTO.Email,
	Password: userDTO.Password,
	Sex:      string(userDTO.Sex),
	Status:   string(userDTO.Status),
	Phone:    userDTO.Phone,
	Birthday: userDTO.Birthday,
}

	// حفظ المستخدم في الـ Repository
	err := u.repo.Create(user)
	if err != nil {
		return model.User{}, err
	}

	return user, nil
}


func (u *UserUsecase) GetUsers() ([]model.User, error) {
	return u.repo.GetAll()
}