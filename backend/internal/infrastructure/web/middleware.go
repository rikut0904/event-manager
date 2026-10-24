package web

import (
	"net/http"
	"strings"

	"backend/internal/infrastructure/clerk"
	"backend/internal/usecase"
	"github.com/labstack/echo/v4"
)

func AuthMiddleware(clerkClient *clerk.Client, authUsecase usecase.AuthUsecase) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if clerkClient == nil {
				return echo.NewHTTPError(http.StatusServiceUnavailable, "Clerkが設定されていません")
			}
			token := bearerToken(c.Request().Header.Get(echo.HeaderAuthorization))
			claims, err := clerkClient.Verify(c.Request().Context(), token)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "ログインが必要です")
			}
			profile, err := clerkClient.Profile(c.Request().Context(), claims.Subject)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "Clerkユーザー情報を取得できません")
			}
			user, err := authUsecase.SyncClerkUser(c.Request().Context(), profile.Subject, profile.Email, profile.Name, profile.Username, profile.AvatarURL)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, "ユーザー情報を同期できません")
			}
			c.Set("userID", user.ID)
			return next(c)
		}
	}
}

func OptionalAuthMiddleware(clerkClient *clerk.Client, authUsecase usecase.AuthUsecase) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if clerkClient != nil {
				token := bearerToken(c.Request().Header.Get(echo.HeaderAuthorization))
				if token != "" {
					if claims, err := clerkClient.Verify(c.Request().Context(), token); err == nil {
						if profile, profileErr := clerkClient.Profile(c.Request().Context(), claims.Subject); profileErr == nil {
							if user, syncErr := authUsecase.SyncClerkUser(c.Request().Context(), profile.Subject, profile.Email, profile.Name, profile.Username, profile.AvatarURL); syncErr == nil {
								c.Set("userID", user.ID)
							}
						}
					}
				}
			}
			return next(c)
		}
	}
}

func bearerToken(header string) string {
	parts := strings.Fields(header)
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return parts[1]
	}
	return ""
}
