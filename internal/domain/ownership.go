package domain

func CheckOwner(userID, ownerID uint) error {
	if userID != ownerID {
		return ErrForbidden
	}

	return nil
}
