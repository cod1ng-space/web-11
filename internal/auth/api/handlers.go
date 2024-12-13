package api

import (
	"net/http"
	"time"

	"github.com/cod1ng-space/web-11/pkg/consts"
	"github.com/cod1ng-space/web-11/pkg/vars"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func (srv *Server) PostLogin(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	if len(username) > 20 || len(password) > 255 {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": vars.ErrDataLimitExceeded.Error(),
		})
	}

	// Если данные неверные, отправляем пользователя подумать
	err := srv.uc.Login(username, password)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": err.Error(),
		})
	}

	// Полезная нагрузка
	claims := jwt.MapClaims{
		"sub": username,
		"exp": time.Now().Add(time.Hour * 72).Unix(),
	}

	// Создание токена с полезной нагрузкой
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Окончательная генерация токена с подписью
	t, err := token.SignedString([]byte(consts.SecretKey))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"token": t,
	})
}

func (srv *Server) PostRegister(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	if len(username) > 20 || len(password) > 255 {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": vars.ErrDataLimitExceeded.Error(),
		})
	}

	err := srv.uc.Register(username, password)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"message": err.Error(),
		})
	}

	return c.NoContent(http.StatusCreated)
}

func (srv *Server) GetProfile(c echo.Context) error {
	claims, ok := srv.uc.JWTPayloadFromRequest(c)
	if !ok {
		return echo.ErrUnauthorized
	}
	name := claims["sub"].(string)
	return c.String(http.StatusOK, "Welcome "+name+"!")
}
