package http

import (
	"net"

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
	"skipper-backend/internal/domain/authorization"
	"skipper-backend/internal/domain/health"

	"github.com/labstack/echo/v5"
)

func NewRouter(
	authHandler *authhttp.Handler,
	userHandler *userhttp.Handler,
	profileHandler *profilehttp.Handler,
	serviceHandler *servicehttp.Handler,
	dictionaryHandler *dictionarieshttp.Handler,
	mentorCardsHandler *mentorcardhttp.Handler,
	mentorApplicationsHandler *mentorapplicationhttp.Handler,
	chatHandler *chathttp.Handler,
	websocketHandler *websocketcontroller.Handler,
	offerHandler *offerhttp.Handler,
	consultationHandler *consultationhttp.Handler,
	reviewHandler *reviewhttp.Handler,
	articleHandler *articlehttp.Handler,
	fileHandler *fileshttp.Handler,
	helpRequestHandler *helphttp.Handler,
	disputeHandler *disputehttp.Handler,
	reportHandler *reporthttp.Handler,
	notificationHandler *notificationhttp.Handler,
	healthchecker health.Postgres,
	authMiddleware echo.MiddlewareFunc,
	permissions *authorization.Permissions,
	globalRateLimiter echo.MiddlewareFunc,
	loginRateLimiter echo.MiddlewareFunc,
	registerRateLimiter echo.MiddlewareFunc,
) *echo.Echo {
	e := echo.NewWithConfig(echo.Config{
		NoGroupAutoRegister404Routes: true,
	})

	_, trustedNetIPv4, _ := net.ParseCIDR("0.0.0.0/0")
	_, trustedNetIPv6, _ := net.ParseCIDR("::/0")

	e.IPExtractor = echo.ExtractIPFromRealIPHeader(
		echo.TrustIPRange(trustedNetIPv4),
		echo.TrustIPRange(trustedNetIPv6),
	)

	e.HTTPErrorHandler = errorHandler
	e.Use(globalRateLimiter)

	registerHealthRoutes(e, healthchecker)
	registerSwaggerRoutes(e)

	authenticated := e.Group("", authMiddleware)

	authHandler.RegisterRoutes(
		e.Group("/auth"),
		authenticated.Group("/auth"),
		permissions,
		loginRateLimiter,
		registerRateLimiter,
	)
	userHandler.RegisterRoutes(authenticated.Group("/user"), permissions)
	userHandler.RegisterAdminRoutes(authenticated.Group("/admin/users"), permissions)
	profileHandler.RegisterRoutes(e.Group("/user/profile"), authenticated.Group("/user/profile"), permissions)
	serviceHandler.RegisterRoutes(e.Group("/user/services"), authenticated.Group("/user/services"), permissions)
	dictionaryHandler.RegisterRoutes(e.Group("/dictionaries"), authenticated.Group("/dictionaries"), permissions)
	mentorCardsHandler.RegisterRoutes(e.Group("/mentors"))
	mentorApplicationsHandler.RegisterRoutes(authenticated.Group("/mentor-applications"))
	mentorApplicationsHandler.RegisterAdminRoutes(authenticated.Group("/admin/mentor-applications"))
	chatHandler.RegisterRoutes(authenticated.Group("/chats"))
	offerHandler.RegisterRoutes(authenticated.Group("/consultation-offers"), permissions)
	consultationHandler.RegisterRoutes(authenticated.Group("/consultations"), permissions)
	reviewHandler.RegisterRoutes(authenticated.Group("/reviews"), permissions)
	articleHandler.RegisterRoutes(e.Group("/articles", middleware.OptionalAuth(authMiddleware)), authenticated.Group("/articles"))
	fileHandler.RegisterRoutes(authenticated.Group("/files"))
	helpRequestHandler.RegisterRoutes(authenticated.Group("/help-requests"))
	disputeHandler.RegisterRoutes(authenticated.Group("/disputes"), authenticated.Group("/admin/disputes"), authenticated.Group("/reviews"))
	reportHandler.RegisterRoutes(authenticated.Group("/reports"), authenticated.Group("/admin/reports"), permissions)
	notificationHandler.RegisterRoutes(authenticated.Group("/notifications"))
	websocketHandler.RegisterRoutes(e.Group(""))

	return e
}
