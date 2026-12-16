package schemas

// UserRequest godoc
type UserRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// UserResponse godoc
type UserResponse struct {
	Token string `json:"token"`
}
