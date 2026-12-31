package profile

type Service struct {
	users      UserRepository
	profiles   MentorProfileRepository
	services   MentorServiceRepository
	presence   Presence
	avatarsURL string
}

func NewService(
	userRepo UserRepository,
	profileRepo MentorProfileRepository,
	serviceRepo MentorServiceRepository,
	presence Presence,
	avatarsURL string,
) *Service {
	return &Service{
		users:      userRepo,
		profiles:   profileRepo,
		services:   serviceRepo,
		presence:   presence,
		avatarsURL: avatarsURL,
	}
}
