package repository

import (
	"database/sql"
	"go-service/model"
)

// UserRepository interface
type UserRepository interface {
	Create(user model.User) error
	GetAll() ([]model.User, error)
}

// UserRepositoryImpl struct
type UserRepositoryImpl struct {
	db *sql.DB
}

// NewUserRepository
func NewUserRepository(db *sql.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

// Create يحفظ مستخدم جديد في قاعدة البيانات
func (r *UserRepositoryImpl) Create(user model.User) error {
	query := `INSERT INTO users (name, email, password, sex, status, phone, birthday) 
			  VALUES ($1,$2,$3,$4,$5,$6,$7)`

	_, err := r.db.Exec(query, user.Name, user.Email, user.Password, user.Sex, user.Status, user.Phone, user.Birthday)
	return err
}

// GetAll جلب جميع المستخدمين
func (r *UserRepositoryImpl) GetAll() ([]model.User, error) {
	rows, err := r.db.Query(`SELECT id, name, email, sex, status, phone, birthday FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Sex, &u.Status, &u.Phone, &u.Birthday); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}