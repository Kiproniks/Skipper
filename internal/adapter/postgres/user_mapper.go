package postgres

import "skipper-backend/internal/domain"

func userToDomain(row userRow) domain.User {
	return domain.User{
		ID:           row.ID,
		Name:         row.Name,
		LastName:     row.LastName,
		Email:        row.Email,
		PhoneNumber:  row.PhoneNumber,
		PasswordHash: row.PasswordHash,
		Role:         row.Role,
		AvatarKey:    row.AvatarKey,
		DateOfBirth:  row.DateOfBirth,
		DisabledAt:   row.DisabledAt,
		LastSeenAt:   row.LastSeenAt,
	}
}

func userToRow(user domain.User) userRow {
	return userRow{
		ID:           user.ID,
		Name:         user.Name,
		LastName:     user.LastName,
		Email:        user.Email,
		PhoneNumber:  user.PhoneNumber,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
		AvatarKey:    user.AvatarKey,
		DateOfBirth:  user.DateOfBirth,
		DisabledAt:   user.DisabledAt,
	}
}
