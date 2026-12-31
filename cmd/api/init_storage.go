package main

import (
	"context"

	"skipper-backend/config"
	"skipper-backend/internal/adapter/jobs"
	"skipper-backend/internal/adapter/postgres"
	"skipper-backend/internal/adapter/s3"
)

func initStorage(ctx context.Context, cfg *config.Config) (*storage, error) {
	pool, err := postgres.Open(ctx, postgres.Config(cfg.Postgres))
	if err != nil {
		return nil, err
	}

	queue, err := jobs.NewQueue(pool)
	if err != nil {
		pool.Close()
		return nil, err
	}

	files := postgres.NewStoredFileRepository(pool, queue)
	users := postgres.NewUserRepository(pool, files, cfg.S3.AvatarsName)
	sessions := postgres.NewRefreshSessionRepository(pool)
	websocketTickets := postgres.NewWebSocketTicketRepository(pool)
	profiles := postgres.NewMentorProfileRepository(pool)
	dictionaries := postgres.NewDictionaryRepository(pool)
	mentorServices := postgres.NewMentorServiceRepository(pool)
	mentorCards := postgres.NewMentorCardRepository(pool)
	mentorApplications := postgres.NewMentorApplicationRepository(pool, files)
	chats := postgres.NewChatRepository(pool, files)
	healthChecker := postgres.NewHealthChecker(pool)

	s3Client := s3.NewS3(cfg.S3)
	if cfg.S3.CheckBucketsOnStartup {
		for _, bucket := range []string{cfg.S3.AvatarsName, cfg.S3.PublicName, cfg.S3.PrivateName} {
			err = s3Client.CheckFileBucket(ctx, bucket)
			if err != nil {
				pool.Close()
				return nil, err
			}
		}
	}

	return &storage{
		postgres: db{
			pool:          pool,
			healthChecker: healthChecker,
		},
		repositories: repositories{
			reports:            postgres.NewReportRepository(pool, files, cfg.S3.AvatarsName),
			notifications:      postgres.NewNotificationRepository(pool),
			disputes:           postgres.NewDisputeRepository(pool),
			helpRequests:       postgres.NewHelpRequestRepository(pool),
			files:              files,
			articles:           postgres.NewArticleRepository(pool),
			reviews:            postgres.NewReviewRepository(pool),
			consultations:      postgres.NewConsultationRepository(pool, queue),
			consultationOffers: postgres.NewConsultationOfferRepository(pool),
			permissions:        postgres.NewPermissionRepository(pool),
			user:               users,
			refresh:            sessions,
			websocketTickets:   websocketTickets,
			mentorProfile:      profiles,
			dictionaries:       dictionaries,
			mentorService:      mentorServices,
			mentorCards:        mentorCards,
			mentorApplications: mentorApplications,
			chats:              chats,
		},
		s3: s3Client,
	}, nil
}
