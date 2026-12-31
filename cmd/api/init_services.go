package main

import (
	"context"
	"fmt"

	"skipper-backend/config"
	websocketcontroller "skipper-backend/internal/controller/websocket"
	"skipper-backend/internal/domain/article"
	domainauth "skipper-backend/internal/domain/auth"
	"skipper-backend/internal/domain/authorization"
	"skipper-backend/internal/domain/chat"
	"skipper-backend/internal/domain/consultation"
	consultationoffer "skipper-backend/internal/domain/consultation_offer"
	"skipper-backend/internal/domain/dictionaries"
	"skipper-backend/internal/domain/dispute"
	"skipper-backend/internal/domain/files"
	"skipper-backend/internal/domain/help_request"
	mentorapplication "skipper-backend/internal/domain/mentor_application"
	mentorcard "skipper-backend/internal/domain/mentor_card"
	profile "skipper-backend/internal/domain/mentor_profile"
	mentorservice "skipper-backend/internal/domain/mentor_service"
	"skipper-backend/internal/domain/notification"
	"skipper-backend/internal/domain/report"
	"skipper-backend/internal/domain/review"
	"skipper-backend/internal/domain/user"
	jwtservice "skipper-backend/pkg/jwt"
	"skipper-backend/pkg/password"
)

func initServices(ctx context.Context, cfg *config.Config, storage *storage) (*services, error) {
	permissions, err := authorization.LoadPermissions(ctx, storage.repositories.permissions)
	if err != nil {
		return nil, fmt.Errorf("load permissions: %w", err)
	}

	accessTokens := jwtservice.New(jwtservice.Config{
		Key:      cfg.JWT.Key,
		Issuer:   cfg.JWT.Issuer,
		Audience: cfg.JWT.Audience,
		TTL:      cfg.JWT.TTL,
	})

	passwords := password.NewArgon2()
	connections := websocketcontroller.NewRegistry(storage.repositories.user)
	fileService := files.NewService(storage.repositories.files, storage.s3, files.Config{
		AvatarBucket:  cfg.S3.AvatarsName,
		PublicBucket:  cfg.S3.PublicName,
		PublicURL:     cfg.S3.PublicURL,
		PrivateBucket: cfg.S3.PrivateName,
		UploadTTL:     cfg.Files.UploadTTL,
		IOTimeout:     cfg.Files.IOTimeout,
		DownloadTTL:   cfg.Files.DownloadTTL,
	})

	authService := domainauth.NewService(
		storage.repositories.user,
		storage.repositories.refresh,
		storage.repositories.websocketTickets,
		accessTokens,
		passwords,
		connections,
		domainauth.Config{
			AccessTTL:  cfg.JWT.TTL,
			RefreshTTL: cfg.RefreshSession.TTL,
		},
	)

	userService := user.NewService(
		storage.repositories.user,
		passwords,
		connections,
		fileService,
		cfg.S3.S3Buckets.AvatarsURL,
	)

	profileService := profile.NewService(
		storage.repositories.user,
		storage.repositories.mentorProfile,
		storage.repositories.mentorService,
		connections,
		cfg.S3.S3Buckets.AvatarsURL,
	)

	mentorService := mentorservice.NewService(storage.repositories.user, storage.repositories.mentorService)
	dictionaryService := dictionaries.NewService(storage.repositories.dictionaries)
	mentorCardsService := mentorcard.NewService(storage.repositories.mentorCards, cfg.S3.S3Buckets.AvatarsURL)
	mentorApplicationsService := mentorapplication.NewService(storage.repositories.mentorApplications, cfg.S3.S3Buckets.AvatarsURL, fileService)
	chatService := chat.NewService(storage.repositories.chats, connections, cfg.S3.S3Buckets.AvatarsURL, fileService)

	disputeService := dispute.NewService(storage.repositories.disputes, connections)

	return &services{
		reports:            report.NewService(storage.repositories.reports, connections),
		notifications:      notification.NewService(storage.repositories.notifications, connections),
		disputes:           disputeService,
		helpRequests:       helprequest.NewService(storage.repositories.helpRequests, cfg.S3.AvatarsURL),
		files:              fileService,
		articles:           article.NewService(storage.repositories.articles, cfg.S3.S3Buckets.AvatarsURL),
		reviews:            review.NewService(storage.repositories.reviews, cfg.S3.S3Buckets.AvatarsURL),
		consultations:      consultation.NewService(storage.repositories.consultations, disputeService),
		consultationOffers: consultationoffer.NewService(storage.repositories.consultationOffers, connections),
		connections:        connections,
		permissions:        permissions,
		jwt:                accessTokens,
		passwords:          passwords,
		auth:               authService,
		user:               userService,
		profile:            profileService,
		mentorService:      mentorService,
		dictionaries:       dictionaryService,
		mentorCards:        mentorCardsService,
		mentorApplications: mentorApplicationsService,
		chats:              chatService,
	}, nil
}
