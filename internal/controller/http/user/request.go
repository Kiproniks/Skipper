package user

type DeleteUserRequest struct {
	CurrentPassword string `json:"current_password"`
}

type PatchUserRequest struct {
	Name        *string `json:"name"`
	LastName    *string `json:"last_name"`
	PhoneNumber *string `json:"phone_number"`
}
