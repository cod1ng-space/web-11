package usecase

import (
	"log"

	"github.com/cod1ng-space/web-11/pkg/consts"
	"github.com/cod1ng-space/web-11/pkg/vars"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func (u *Usecase) Login(username, password string) error {

	// Проверка на существование логина
	ok, err := u.p.CheckLoginExit(username)
	if err != nil {
		return err
	}
	if !ok {
		return vars.ErrUserNotExist
	}

	// Проверка пароля
	ok, err = u.p.CheckUserData(username, password)
	if err != nil {
		return err
	}
	if !ok {
		return vars.ErrUserNotExist
	}

	return nil
}

func (u *Usecase) Register(username, password string) error {

	// Проверка на существование логина
	ok, err := u.p.CheckLoginExit(username)
	if err != nil {
		return err
	}
	if ok {
		return vars.ErrUserAlreadyExist
	}

	// Запись в базу данных
	err = u.p.InsertUserData(username, password)
	if err != nil {
		return err
	}

	return nil
}

func (u *Usecase) JWTPayloadFromRequest(c echo.Context) (jwt.MapClaims, bool) { // Возвращаем полезную нагрузку токена из запроса
	token, ok := c.Get(consts.ContextKeyUser).(*jwt.Token) // по умолчанию токен хранится под ключом `user`. Этот ключ мы храним в contextKeyUser
	if !ok {
		log.Println("JWT token missing or invalid")
		return nil, false
	}
	claims, ok := token.Claims.(jwt.MapClaims) // по умолчанию тип полезной нагрузки `jwt.MapClaims`
	if !ok {
		log.Println("Failed to cast claims as jwt.MapClaims")
		return nil, false
	}
	return claims, true
}
