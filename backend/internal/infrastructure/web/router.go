package web

import (
	"strings"

	"backend/internal/infrastructure/clerk"
	"backend/internal/interface/handler"
	"backend/internal/usecase"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewRouter(
	healthHandler *handler.HealthHandler,
	authHandler *handler.AuthHandler,
	eventHandler *handler.EventHandler,
	clerkClient *clerk.Client,
	appOrigin string,
	authUsecase usecase.AuthUsecase,
) *echo.Echo {
	e := echo.New()

	// The same canonical app origin is used for the frontend redirect and CORS.
	allowedOrigins := []string{normalizeOrigin(appOrigin)}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{echo.GET, echo.PUT, echo.POST, echo.DELETE, echo.PATCH, echo.OPTIONS},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))

	e.GET("/health", healthHandler.HealthCheck)
	e.POST("/auth/link-connpass", authHandler.LinkConnpass, AuthMiddleware(clerkClient, authUsecase))

	// 公開閲覧用
	e.GET("/api/v1/events/published", eventHandler.GetPublished)
	e.GET("/api/v1/events/view/:id", eventHandler.GetByID, OptionalAuthMiddleware(clerkClient, authUsecase))
	e.GET("/api/v1/events/public/:display_id", eventHandler.GetPublicByDisplayID)

	// Protected routes
	r := e.Group("/api/v1")
	r.Use(AuthMiddleware(clerkClient, authUsecase))
	r.GET("/users/me", authHandler.CurrentUser)

	// Event routes
	r.POST("/events", eventHandler.Create)
	r.PATCH("/events/:id", eventHandler.Update)
	r.DELETE("/events/:id", eventHandler.Delete)
	r.GET("/events/me", eventHandler.GetMyEvents)
	r.GET("/events/:id", eventHandler.GetByID)

	return e
}

func normalizeOrigin(origin string) string {
	return strings.TrimRight(strings.TrimSpace(origin), "/")
}
