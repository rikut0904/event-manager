package handler

import (
	"net/http"
	"net/url"
	"strings"

	"backend/internal/infrastructure/auth"
	"backend/internal/infrastructure/session"
	"backend/internal/usecase"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authUsecase usecase.AuthUsecase
	identity    *auth.Client
	appSession  *session.Manager
	frontendURL string
}

func NewAuthHandler(u usecase.AuthUsecase, identityClient *auth.Client, frontendOrigin string, appSession *session.Manager) *AuthHandler {
	return &AuthHandler{authUsecase: u, identity: identityClient, appSession: appSession, frontendURL: strings.TrimRight(frontendOrigin, "/")}
}

func (h *AuthHandler) Begin(c echo.Context) error {
	intent := c.Param("intent")
	if intent != "login" && intent != "signup" {
		return echo.NewHTTPError(404)
	}
	return h.identity.Page(c, intent == "signup")
}
func (h *AuthHandler) Callback(c echo.Context) error {
	id, u, err := h.identity.Verify(c)
	if err != nil {
		return err
	}
	if _, err := h.authUsecase.SyncFirebaseUser(c.Request().Context(), id, u.Email); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "ユーザー情報を保存できませんでした")
	}
	appCookie, err := h.appSession.Issue(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "アプリセッションを発行できませんでした")
	}
	c.SetCookie(appCookie)
	return c.JSON(200, map[string]string{"next": h.frontendRedirect("/home")})
}
func (h *AuthHandler) BeginLogout(c echo.Context) error {
	c.SetCookie(h.appSession.ClearCookie())
	return c.Redirect(302, h.frontendRedirect("/"))
}
func (h *AuthHandler) frontendRedirect(path string) string {
	if h.frontendURL == "" {
		return path
	}
	parsed, err := url.Parse(path)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return h.frontendURL + "/"
	}
	return h.frontendURL + path
}

func (h *AuthHandler) CurrentUser(c echo.Context) error {
	userID, ok := c.Get("userID").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "ログインが必要です")
	}
	user, err := h.authUsecase.GetUser(c.Request().Context(), userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "ユーザーが見つかりません")
	}
	return c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) LinkConnpass(c echo.Context) error {
	userID, ok := c.Get("userID").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "認証情報がありません")
	}

	var req struct {
		ConnpassID string `json:"connpass_id"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := h.authUsecase.LinkConnpass(c.Request().Context(), userID, req.ConnpassID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.NoContent(http.StatusNoContent)
}
