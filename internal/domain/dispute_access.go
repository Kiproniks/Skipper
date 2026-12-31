package domain

import "time"

func CheckDisputeOpen(item Consultation, userID uint, now time.Time) error {
	if userID == item.Offer.MentorID {
		if item.Status == ConsultationAwaitingConfirmation || item.Status == ConsultationCompleted {
			return nil
		}
	} else {
		err := CheckOwner(userID, item.Offer.MenteeID)
		if err != nil {
			return ErrNotFound
		}
		if item.Status == ConsultationAwaitingConfirmation && item.AwaitingSince != nil && now.Before(item.AwaitingSince.Add(24*time.Hour)) {
			return nil
		}
	}
	return ErrInvalidState
}

func CheckDisputeRead(item Dispute, userID uint, canReadAny bool) error {
	if canReadAny || userID == item.MentorID || (item.MenteeID != nil && *item.MenteeID == userID) || (item.AdminID != nil && *item.AdminID == userID) {
		return nil
	}
	return ErrNotFound
}

func CheckDisputeClaim(item Dispute, userID uint) error {
	if item.AdminID != nil {
		if *item.AdminID == userID {
			return nil
		}
		return ErrDisputeConflict
	}
	if item.Status != DisputeOpen {
		return ErrInvalidState
	}
	if userID == item.MentorID || (item.MenteeID != nil && *item.MenteeID == userID) {
		return ErrForbidden
	}
	return nil
}

func CheckDisputeRepeat(item Dispute, userID uint, reason string, comment *string) error {
	if item.OpenedBy != userID || item.Reason != reason || !equalDisputeText(item.Comment, comment) {
		return ErrDisputeConflict
	}
	return nil
}

func CheckDisputeClose(item Dispute, userID uint, decision, comment *string) error {
	if item.AdminID == nil || *item.AdminID != userID {
		return ErrForbidden
	}
	if item.Status == DisputeClosed && (!equalDisputeText(item.Decision, decision) || !equalDisputeText(item.DecisionComment, comment)) {
		return ErrDisputeConflict
	}
	return nil
}

func equalDisputeText(first, second *string) bool {
	return (first == nil && second == nil) || (first != nil && second != nil && *first == *second)
}
