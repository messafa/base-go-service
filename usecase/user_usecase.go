package usecase

import (
	"go-service/model"
	"go-service/repository"
)

type UserUsecase interface {
	CreateUser(user model.User) error
	GetUsers() ([]model.User, error)
}

type userUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(r repository.UserRepository) UserUsecase {
	return &userUsecase{repo: r}
}

func (u *userUsecase) CreateUser(user model.User) error {
	// هنا ممكن تضيف validation أو business logic
	return u.repo.Create(user)
}

func (u *userUsecase) GetUsers() ([]model.User, error) {
	return u.repo.GetAll()
}