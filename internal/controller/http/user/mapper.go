package user

import domainuser "skipper-backend/internal/domain/user"

func userToResponse(user *domainuser.UserOutput) UserResponse {
	return UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		LastName:    user.LastName,
		Email:       user.Email,
		Role:        user.Role,
		PhoneNumber: user.PhoneNumber,
		DateOfBirth: user.DateOfBirth,
		AvatarURL:   user.AvatarURL,
	}
}
