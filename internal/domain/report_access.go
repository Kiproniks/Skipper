package domain

import "slices"

func CheckReviewReportAccess(reporterID, authorID, mentorID uint) error {
	if reporterID == authorID || reporterID == mentorID {
		return ErrForbidden
	}
	return nil
}

func CheckReportUpdate(item Report, adminID uint, update ReportUpdate) (bool, error) {
	if update.Status == ReportInReview {
		if item.Status == ReportNew {
			return true, nil
		}
		if item.AdminID != nil && *item.AdminID == adminID {
			return false, nil
		}
		return false, ErrReportConflict
	}

	if item.Status == ReportNew {
		return false, ErrReportConflict
	}
	err := CheckOwner(adminID, *item.AdminID)
	if err != nil {
		return false, err
	}

	decision := update.Decision
	if item.Status == ReportClosed {
		if item.Decision.Action == decision.Action && item.Decision.Comment == decision.Comment &&
			slices.Equal(item.Decision.Fields, decision.Fields) {
			return false, nil
		}
		return false, ErrReportConflict
	}

	if decision.Action == ReportDismiss ||
		(item.TargetType == ReportProfile && decision.Action == ReportResetProfileFields) ||
		(item.TargetType == ReportReview && decision.Action == ReportDeleteReview) {
		return true, nil
	}
	return false, &FieldError{
		Err:    ErrValidation,
		Fields: map[string]string{"decision.action": "action is not allowed for this target"},
	}
}

func ProfileDescriptionUnavailable() error {
	return &FieldError{
		Err:    ErrValidation,
		Fields: map[string]string{"decision.fields": "description requires a mentor profile"},
	}
}
