package handler

import (
	"REST_API/internal/auth"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

func AuthMiddleware(tok *auth.Tokenization) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			token, found := strings.CutPrefix(header, "Bearer ")
			if !found || token == "" {
				c.Logger().Warn("auth failed: missing or malformed bearer token",
					"method", c.Request().Method,
					"path", c.Request().URL.Path,
					"remote_ip", c.RealIP(),
				)
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			claim, err := tok.ParseToken(token)
			if err != nil {
				c.Logger().Warn("auth failed: invalid token",
					"method", c.Request().Method,
					"path", c.Request().URL.Path,
					"remote_ip", c.RealIP(),
					"error", err,
				)
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			c.Set("claims", claim)
			return next(c)
		}
	}
}
func RequireSelfOrRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			cl, ok := c.Get("claims").(*auth.Claim)
			if !ok {
				c.Logger().Warn("authz failed: missing claims in context",
					"method", c.Request().Method,
					"path", c.Request().URL.Path,
					"remote_ip", c.RealIP(),
				)
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			if slices.Contains(roles, cl.Role) {
				return next(c)
			}
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.Logger().Warn("authz failed: invalid target id",
					"actor_id", cl.Id,
					"target_id", c.Param("id"),
					"path", c.Request().URL.Path,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusBadRequest, "id must be a number")
			}
			if cl.Id != id {
				c.Logger().Warn("authz failed: forbidden",
					"actor_id", cl.Id,
					"actor_role", cl.Role,
					"target_id", id,
					"method", c.Request().Method,
					"path", c.Request().URL.Path,
					"remote_ip", c.RealIP(),
				)
				return echo.NewHTTPError(http.StatusForbidden, "forbidden")
			}
			return next(c)
		}
	}
}
