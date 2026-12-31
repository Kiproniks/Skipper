package domain

func CheckArticleCreate(role string) error {
	if role != MentorRole {
		return ErrForbidden
	}
	return nil
}

func CheckArticleUpdate(userID, authorID uint, moderationStatus *string) error {
	err := CheckOwner(userID, authorID)
	if err != nil {
		return err
	}
	if moderationStatus != nil && *moderationStatus == ArticlePendingReview {
		return ErrArticleModerationConflict
	}
	return nil
}
