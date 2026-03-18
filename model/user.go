package model

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name" validate:"required,min=4"`
	Phone    string `json:"phone,omitempty" validate:"max=15"`
	Sex      string `json:"sex,omitempty" validate:"omitempty,oneof=male female"` 
	Status   string `json:"status,omitempty"`                                    
	Birthday string `json:"birthday,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6,max=20"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}