package mentorapplication

import (
	"context"
	"time"

	"skipper-backend/internal/domain"
)

func (s *Service) Create(ctx context.Context, userID uint, input CreateInput) (*domain.MentorApplication, error) {
	normalizeCreateInput(&input)

	err := validateCreateInput(&input)
	if err != nil {
		return nil, err
	}

	dateOfBirth, err := parseApplicationDateOfBirth(input.DateOfBirth)
	if err != nil {
		return nil, err
	}
	fileChanges := domain.ApplicationFileChanges{}
	if len(input.Files) > 0 {
		upload, err := s.files.Upload(ctx, userID, domain.FileApplication, input.Files)
		if err != nil {
			return nil, err
		}
		fileChanges.UploadID = &upload.ID
	}

	application, err := s.applications.Create(
		ctx,
		userID,
		input.IndustryID,
		input.SkillIDs,
		input.WorkExperience,
		input.ApplicantComment,
		dateOfBirth,
		fileChanges,
	)
	if err != nil && fileChanges.UploadID != nil {
		s.files.Abort(ctx, *fileChanges.UploadID)
	}
	return application, err
}

func (s *Service) List(ctx context.Context, userID uint) ([]domain.MentorApplication, error) {
	err := s.applications.CheckActiveUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.applications.ListByUserID(ctx, userID)
}

func (s *Service) Patch(ctx context.Context, userID uint, rawID string, input PatchInput) (*domain.MentorApplication, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	domain.NormalizeMentorWorkExperience(input.WorkExperience)
	err = validatePatchInput(&input)
	if err != nil {
		return nil, err
	}

	var dateOfBirth *time.Time
	if input.DateOfBirth != nil {
		date, err := parseApplicationDateOfBirth(*input.DateOfBirth)
		if err != nil {
			return nil, err
		}
		dateOfBirth = &date
	}
	fileChanges := domain.ApplicationFileChanges{RemoveIDs: make([]uint, len(input.RemoveAttachmentIDs))}
	for i, id := range input.RemoveAttachmentIDs {
		fileChanges.RemoveIDs[i] = uint(id)
	}
	if len(input.Files) > 0 {
		application, err := s.applications.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		fieldsChanged := input.IndustryID != nil || input.SkillIDs != nil || input.WorkExperience != nil || input.ApplicantComment != nil || input.DateOfBirth != nil
		err = domain.CheckMentorApplicationPatch(userID, application.UserID, application.Status, fieldsChanged, true, len(fileChanges.RemoveIDs))
		if err != nil {
			return nil, err
		}
		if len(application.Attachments)-len(fileChanges.RemoveIDs)+len(input.Files) > 5 {
			return nil, &domain.FieldError{Err: domain.ErrValidation, Fields: map[string]string{"files": "application must contain at most 5 attachments"}}
		}
		upload, err := s.files.Upload(ctx, userID, domain.FileApplication, input.Files)
		if err != nil {
			return nil, err
		}
		fileChanges.UploadID = &upload.ID
	}

	application, err := s.applications.Patch(
		ctx,
		userID,
		id,
		input.IndustryID,
		input.SkillIDs,
		input.WorkExperience,
		input.ApplicantComment,
		dateOfBirth,
		fileChanges,
	)
	if err != nil && fileChanges.UploadID != nil {
		s.files.Abort(ctx, *fileChanges.UploadID)
	}
	return application, err
}

func (s *Service) Delete(ctx context.Context, userID uint, rawID string) error {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return err
	}

	return s.applications.Delete(ctx, userID, id)
}

func (s *Service) Get(ctx context.Context, userID uint, canReadAny bool, rawID string) (*domain.MentorApplication, error) {
	id, err := domain.ParseBigIntID(rawID)
	if err != nil {
		return nil, err
	}

	err = s.applications.CheckActiveUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	application, err := s.applications.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if application.UserID != userID && !canReadAny {
		return nil, domain.ErrForbidden
	}

	return application, nil
}
