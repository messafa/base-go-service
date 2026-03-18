package dto

// CreateUserDTO 
type CreateUserDTO struct {
	Name  string `json:"name" validate:"required,min=4"`
	Email string `json:"email" validate:"required,email"`
}

// UserResponseDTO
type UserResponseDTO struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`  
	Count   int         `json:"count,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}