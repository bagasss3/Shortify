package middleware

import (
	"net/http"
	"strings"

	"github.com/bagasss3/Shortify/internal/token"
	"github.com/labstack/echo/v4"
)

const (
	AuthorizationHeaderKey  = "authorization"
	AuthorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
)

func AuthMiddleware(tokenMaker token.Maker) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authorizationHeader := c.Request().Header.Get(AuthorizationHeaderKey)

			if len(authorizationHeader) == 0 {
				return echo.NewHTTPError(http.StatusUnauthorized, "authorization header is not provided")
			}

			fields := strings.Fields(authorizationHeader)
			if len(fields) < 2 {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			authorizationType := strings.ToLower(fields[0])
			if authorizationType != AuthorizationTypeBearer {
				return echo.NewHTTPError(http.StatusUnauthorized, "unsupported authorization type")
			}

			accessToken := fields[1]
			payload, err := tokenMaker.VerifyToken(accessToken)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
			}

			c.Set(AuthorizationPayloadKey, payload)
			return next(c)
		}
	}
}

func GetUserID(c echo.Context) string {
	payload, ok := c.Get(AuthorizationPayloadKey).(*token.Payload)
	if !ok {
		return ""
	}
	return payload.UserID
}
