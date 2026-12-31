package article

import "skipper-backend/internal/domain"

func checkHiddenListAccess(userID uint, filter domain.ArticleFilter) error {
	if !filter.IncludeHidden {
		return nil
	}
	if userID == 0 {
		return domain.ErrUnauthorized
	}
	if filter.MentorID == nil {
		return &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"mentor_id": "is required when include_hidden is true"}}
	}
	return domain.CheckOwner(userID, uint(*filter.MentorID))
}

func checkReadAccess(userID uint, canModerate bool, item domain.Article) error {
	if item.Visibility == domain.ArticlePublished {
		return nil
	}
	if userID == 0 {
		return domain.ErrNotFound
	}
	if canModerate {
		return nil
	}
	err := domain.CheckOwner(userID, item.Author.ID)
	if err != nil {
		return domain.ErrNotFound
	}
	return nil
}
