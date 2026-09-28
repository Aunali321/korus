package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/Aunali321/korus/internal/models"
	"github.com/Aunali321/korus/internal/services"
)

func Auth(auth *services.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			token := requestToken(c)
			if token == "" {
				return missingToken()
			}
			session, err := auth.ValidateToken(c.Request().Context(), token)
			if err != nil {
				return invalidToken()
			}
			setSession(c, session)
			return next(c)
		}
	}
}

// MediaAuth guards routes that serve a song's audio. Players cannot attach
// headers or refresh credentials, so besides a session token these routes accept
// a media token issued for the song in the :id path parameter.
func MediaAuth(auth *services.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			token := requestToken(c)
			if token == "" {
				return missingToken()
			}
			ctx := c.Request().Context()
			session, err := auth.ValidateToken(ctx, token)
			if err != nil {
				songID, parseErr := strconv.ParseInt(c.Param("id"), 10, 64)
				if parseErr != nil {
					return invalidToken()
				}
				if session, err = auth.ValidateMediaToken(ctx, token, songID); err != nil {
					return invalidToken()
				}
			}
			setSession(c, session)
			return next(c)
		}
	}
}

// setSession exposes the session to handlers, with its user under "user" for
// the handlers that need only that.
func setSession(c echo.Context, session models.Session) {
	c.Set("session", session)
	c.Set("user", session.User)
}

// requestToken reads the bearer header, falling back to the query parameter
// media players use.
func requestToken(c echo.Context) string {
	parts := strings.SplitN(c.Request().Header.Get("Authorization"), " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return c.QueryParam("token")
}

func missingToken() error {
	return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{"error": "missing authorization", "code": "UNAUTHORIZED"})
}

func invalidToken() error {
	return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{"error": "invalid token", "code": "UNAUTHORIZED"})
}

func AdminOnly(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		v := c.Get("user")
		if v == nil {
			return echo.NewHTTPError(http.StatusUnauthorized, map[string]string{"error": "unauthorized", "code": "UNAUTHORIZED"})
		}
		user := v.(models.User)
		if user.Role != "admin" {
			return echo.NewHTTPError(http.StatusForbidden, map[string]string{"error": "forbidden", "code": "FORBIDDEN"})
		}
		return next(c)
	}
}
