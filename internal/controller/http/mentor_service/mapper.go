package mentorservice

import domainservice "skipper-backend/internal/domain/mentor_service"

func serviceToResponse(service *domainservice.ServiceOutput) ServiceResponse {
	return ServiceResponse{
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

func servicesToResponse(services *domainservice.ServicesOutput) ServicesResponse {
	response := ServicesResponse{Services: make([]ServiceResponse, len(services.Services))}
	for i := range services.Services {
		response.Services[i] = serviceToResponse(&services.Services[i])
	}
	return response
}

func createServiceToInput(userID uint, request CreateServiceRequest) domainservice.CreateServiceInput {
	return domainservice.CreateServiceInput{
		UserID:                 userID,
		Title:                  request.Title,
		Description:            request.Description,
		SessionsCount:          request.SessionsCount,
		SessionDurationMinutes: request.SessionDurationMinutes,
		PriceAmount:            request.PriceAmount,
		Currency:               request.Currency,
		IsActive:               request.IsActive,
	}
}

func patchServiceToInput(userID uint, id string, request PatchServiceRequest) domainservice.PatchServiceInput {
	return domainservice.PatchServiceInput{
		UserID:                 userID,
		ID:                     id,
		Title:                  request.Title,
		Description:            request.Description,
		SessionsCount:          request.SessionsCount,
		SessionDurationMinutes: request.SessionDurationMinutes,
		PriceAmount:            request.PriceAmount,
		Currency:               request.Currency,
		IsActive:               request.IsActive,
	}
}
