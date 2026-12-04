package main

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

func authmiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		header := c.Request().Header.Get("Authorization")
		token, found := strings.CutPrefix(header, "Bearer ")
		if !found || token == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, "Ne hvatat prav ")
		}
		claim, err := parseToken(token)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
		}
		c.Set("claims", claim)
		return next(c)
	}
}
