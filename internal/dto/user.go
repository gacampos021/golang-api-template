package dto

import "study-api/internal/models"

type CreateUserRequest struct {
	User     string `json:"user" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name"`
	Age      int8   `json:"age"`
}

type UpdateUserRequest struct {
	Name *string `json:"name"`
	Age  *int8   `json:"age"`
}
type ChangePermissionRequest struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

type userResponse struct {
	ID    string `json:"id"`
	User  string `json:"user"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Age   int8   `json:"age"`
}

func UserResponse(u *models.User) userResponse {
	return userResponse{
		ID:    u.ID.Hex(),
		User:  u.UserName,
		Email: u.Email,
		Name:  u.Name,
		Age:   u.Age,
	}
}

func UserResponseList(users []models.User) []userResponse {
	out := make([]userResponse, 0, len(users))
	for i := range users {
		out = append(out, UserResponse(&users[i]))
	}
	return out
}
