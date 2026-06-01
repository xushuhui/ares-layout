package api

type CreateUserRequest struct {
	Name  string `json:"name"  binding:"required,max=100"`
	Email string `json:"email" binding:"required,email"`
}

type CreateUserResponse struct {
	ID int64 `json:"id"`
}

type UpdateUserRequest struct {
	Name  string `json:"name"  binding:"required,max=100"`
	Email string `json:"email" binding:"required,email"`
}

type UserResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ListUserResponse struct {
	Total int64           `json:"total"`
	List  []*UserResponse `json:"list"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
