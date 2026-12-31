package domain

func CheckHelpRequestCreate(role string) error {
	if role != DefaultUserRole && role != MentorRole {
		return ErrForbidden
	}
	return nil
}

func CheckHelpRequestRead(userID uint, canReadOpen bool, item HelpRequest) error {
	if canReadOpen && item.Status == HelpRequestOpen {
		return nil
	}
	return CheckHelpRequestOwner(userID, item.Author.ID)
}

func CheckHelpRequestOwner(userID, authorID uint) error {
	err := CheckOwner(userID, authorID)
	if err != nil {
		return ErrNotFound
	}
	return nil
}
