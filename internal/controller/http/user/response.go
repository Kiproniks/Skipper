package user

type AvatarResponse struct {
	AvatarURL string `json:"avatar_url"`
}

type UserResponse struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	LastName    string  `json:"last_name"`
	Email       string  `json:"email"`
	Role        string  `json:"role"`
	PhoneNumber *string `json:"phone_number"`
	DateOfBirth *string `json:"date_of_birth"`
	AvatarURL   *string `json:"avatar_url"`
}
