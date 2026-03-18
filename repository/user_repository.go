package repository

import (
	"database/sql"
	"go-service/model"
)

type UserRepository interface {
	Create(user model.User) error
	GetAll() ([]model.User, error)
}

type userRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{DB: db}
}

func (r *userRepository) Create(user model.User) error {
	query := "INSERT INTO users(name, email) VALUES($1, $2)"
	_, err := r.DB.Exec(query, user.Name, user.Email)
	return err
}

func (r *userRepository) GetAll() ([]model.User, error) {
	rows, err := r.DB.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User

	for rows.Next() {
		var u model.User
		rows.Scan(&u.ID, &u.Name, &u.Email)
		users = append(users, u)
	}

	return users, nil
}