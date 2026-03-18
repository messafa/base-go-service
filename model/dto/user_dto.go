package dto

import "go-service/model/enum"

type CreateUserDTO struct {
	Name     string      `json:"name" validate:"required,min=4"`
	Phone    string      `json:"phone,omitempty" validate:"omitempty,max=15"`
	Sex      enum.Sex    `json:"sex" validate:"required,oneof=male female"`
	Birthday string      `json:"birthday,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Email    string      `json:"email" validate:"required,email"`
	Password string      `json:"password" validate:"required,min=6,max=20"`
	Status   enum.Status `json:"status,omitempty" validate:"omitempty,oneof=active inactive banned"`
}

type UserResponseDTO struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Count   int         `json:"count,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type UpdateUserDTO struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,min=4"`
	Phone    *string `json:"phone,omitempty" validate:"omitempty,max=15"`
	Sex      *enum.Sex    `json:"sex,omitempty" validate:"omitempty,oneof=male female"`
	Birthday *string `json:"birthday,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Email    *string `json:"email,omitempty" validate:"omitempty,email"`
	Password *string `json:"password,omitempty" validate:"omitempty,min=6,max=20"`
}