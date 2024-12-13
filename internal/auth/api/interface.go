package api

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type Usecase interface {
	Login(string, string) error
	Register(string, string) error
	JWTPayloadFromRequest(echo.Context) (jwt.MapClaims, bool)
}
