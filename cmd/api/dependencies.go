package main

import (
	"skipper-backend/internal/adapter/postgres"
	"skipper-backend/internal/adapter/s3"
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

	"github.com/jackc/pgx/v5/pgxpool"
)

type storage struct {
	postgres     db
	repositories repositories
	s3           *s3.S3
}

type db struct {
	pool          *pgxpool.Pool
	healthChecker *postgres.HealthChecker
}

type repositories struct {
	reports            *postgres.ReportRepository
	notifications      *postgres.NotificationRepository
	disputes           *postgres.DisputeRepository
	helpRequests       *postgres.HelpRequestRepository
	files              *postgres.StoredFileRepository
	articles           *postgres.ArticleRepository
	reviews            *postgres.ReviewRepository
	consultations      *postgres.ConsultationRepository
	consultationOffers *postgres.ConsultationOfferRepository
	permissions        *postgres.PermissionRepository
	user               *postgres.UserRepository
	refresh            *postgres.RefreshSessionRepository
	websocketTickets   *postgres.WebSocketTicketRepository
	mentorProfile      *postgres.MentorProfileRepository
	dictionaries       *postgres.DictionaryRepository
	mentorService      *postgres.MentorServiceRepository
	mentorCards        *postgres.MentorCardRepository
	mentorApplications *postgres.MentorApplicationRepository
	chats              *postgres.ChatRepository
}

type services struct {
	reports            *report.Service
	notifications      *notification.Service
	disputes           *dispute.Service
	helpRequests       *helprequest.Service
	files              *files.Service
	articles           *article.Service
	reviews            *review.Service
	consultations      *consultation.Service
	consultationOffers *consultationoffer.Service
	connections        *websocketcontroller.Registry
	permissions        *authorization.Permissions
	jwt                *jwtservice.TokenService
	passwords          *password.Argon2
	auth               *domainauth.Service
	user               *user.Service
	profile            *profile.Service
	mentorService      *mentorservice.Service
	dictionaries       *dictionaries.Service
	mentorCards        *mentorcard.Service
	mentorApplications *mentorapplication.Service
	chats              *chat.Service
}
