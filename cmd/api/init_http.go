package main

import (
	"skipper-backend/config"
	httpcontroller "skipper-backend/internal/controller/http"
	articlehttp "skipper-backend/internal/controller/http/article"
	authhttp "skipper-backend/internal/controller/http/auth"
	chathttp "skipper-backend/internal/controller/http/chat"
	consultationhttp "skipper-backend/internal/controller/http/consultation"
	offerhttp "skipper-backend/internal/controller/http/consultation_offer"
	dictionarieshttp "skipper-backend/internal/controller/http/dictionaries"
	disputehttp "skipper-backend/internal/controller/http/dispute"
	fileshttp "skipper-backend/internal/controller/http/files"
	helphttp "skipper-backend/internal/controller/http/help_request"
	mentorapplicationhttp "skipper-backend/internal/controller/http/mentor_application"
	mentorcardhttp "skipper-backend/internal/controller/http/mentor_card"
	profilehttp "skipper-backend/internal/controller/http/mentor_profile"
	servicehttp "skipper-backend/internal/controller/http/mentor_service"
	"skipper-backend/internal/controller/http/middleware"
	notificationhttp "skipper-backend/internal/controller/http/notification"
	reporthttp "skipper-backend/internal/controller/http/report"
	reviewhttp "skipper-backend/internal/controller/http/review"
	userhttp "skipper-backend/internal/controller/http/user"
	websocketcontroller "skipper-backend/internal/controller/websocket"

	"github.com/labstack/echo/v5"
)

func initHttp(services *services, storage *storage, cfg config.HTTPConfig) *echo.Echo {
	authMiddleware := middleware.NewAuthMiddleware(services.jwt)

	globalRateLimiter := middleware.NewIPRateLimiter(
		cfg.Rate,
		cfg.Burst,
	)

	loginRateLimiter := middleware.NewIPRateLimiter(
		cfg.LoginRatePerMinute/60,
		cfg.LoginBurst,
	)

	registerRateLimiter := middleware.NewIPRateLimiter(
		cfg.RegisterRatePerMinute/60,
		cfg.RegisterBurst,
	)

	authHandler := authhttp.NewHandler(services.auth, cfg)
	userHandler := userhttp.NewHandler(services.user, cfg)
	disputeHandler := disputehttp.NewHandler(services.disputes, services.permissions)
	profileHandler := profilehttp.NewHandler(services.profile)
	serviceHandler := servicehttp.NewHandler(services.mentorService)
	dictionaryHandler := dictionarieshttp.NewHandler(services.dictionaries)
	mentorCardsHandler := mentorcardhttp.NewHandler(services.mentorCards)
	mentorApplicationsHandler := mentorapplicationhttp.NewHandler(services.mentorApplications, services.permissions)
	chatHandler := chathttp.NewHandler(services.chats)
	offerHandler := offerhttp.NewHandler(services.consultationOffers)
	consultationHandler := consultationhttp.NewHandler(services.consultations)
	reviewHandler := reviewhttp.NewHandler(services.reviews, services.permissions)
	articleHandler := articlehttp.NewHandler(services.articles, services.permissions)
	fileHandler := fileshttp.NewHandler(services.files, services.permissions)
	helpRequestHandler := helphttp.NewHandler(services.helpRequests, services.permissions)
	reportHandler := reporthttp.NewHandler(services.reports)
	notificationHandler := notificationhttp.NewHandler(services.notifications)
	websocketHandler := websocketcontroller.NewHandler(services.auth, services.chats, services.notifications, services.connections, cfg)

	router := httpcontroller.NewRouter(
		authHandler,
		userHandler,
		profileHandler,
		serviceHandler,
		dictionaryHandler,
		mentorCardsHandler,
		mentorApplicationsHandler,
		chatHandler,
		websocketHandler,
		offerHandler,
		consultationHandler,
		reviewHandler,
		articleHandler,
		fileHandler,
		helpRequestHandler,
		disputeHandler,
		reportHandler,
		notificationHandler,
		storage.postgres.healthChecker,
		authMiddleware,
		services.permissions,
		globalRateLimiter,
		loginRateLimiter,
		registerRateLimiter,
	)

	return router
}
