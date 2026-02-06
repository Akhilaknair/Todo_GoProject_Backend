package model

type User struct {
	Id    string `json:"userId" db:"user_id"`
	Name  string `json:"name" db:"name"`
	Email string `json:"email" db:"email"`
	Age   int    `json:"age" db:"age"`
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,gte=3,lte=8"`
	Age      int    `json:"age"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,gte=3,lte=18"`
}

type LoginData struct {
	ID           string `db:"user_id"`
	PasswordHash string `db:"password"`
}
