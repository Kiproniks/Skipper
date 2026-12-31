package mentorservice

import "skipper-backend/internal/domain"

func serviceToOutput(service *domain.MentorService) *ServiceOutput {
	return &ServiceOutput{
		ID:                     service.ID,
		Title:                  service.Title,
		Description:            service.Description,
		SessionsCount:          service.SessionsCount,
		SessionDurationMinutes: service.SessionDurationMinutes,
		PriceAmount:            service.PriceAmount,
		Currency:               service.Currency,
		IsActive:               service.IsActive,
	}
}

func createServiceToDomain(input *CreateServiceInput) domain.MentorService {
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	return domain.MentorService{
		UserID:                 input.UserID,
		Title:                  input.Title,
		Description:            input.Description,
		SessionsCount:          input.SessionsCount,
		SessionDurationMinutes: input.SessionDurationMinutes,
		PriceAmount:            *input.PriceAmount,
		Currency:               input.Currency,
		IsActive:               isActive,
	}
}

func patchServiceToDomain(input *PatchServiceInput) domain.MentorServiceChanges {
	return domain.MentorServiceChanges{
		Title:                  input.Title,
		Description:            input.Description,
		SessionsCount:          input.SessionsCount,
		SessionDurationMinutes: input.SessionDurationMinutes,
		PriceAmount:            input.PriceAmount,
		Currency:               input.Currency,
		IsActive:               input.IsActive,
	}
}
