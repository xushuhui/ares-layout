package api

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateUserReply struct {
	ID int64 `json:"id"`
}

type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserReply struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ListUserReply struct {
	Total int64        `json:"total"`
	List  []*UserReply `json:"list"`
}

type MessageReply struct {
	Message string `json:"message"`
}
