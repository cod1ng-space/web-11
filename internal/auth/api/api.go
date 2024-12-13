package api

import (
	"fmt"

	"github.com/cod1ng-space/web-11/pkg/consts"

	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

type Server struct {
	maxSize int

	server  *echo.Echo
	address string

	uc Usecase
}

func NewServer(ip string, port int, maxSize int, uc Usecase) *Server {
	api := Server{
		maxSize: maxSize,
		uc:      uc,
	}

	api.server = echo.New()
	api.server.POST("/login", api.PostLogin)
	api.server.POST("/register", api.PostRegister)

	api.address = fmt.Sprintf("%s:%d", ip, port)
	r := api.server.Group("")

	// Конфигурация middleware

	config := echojwt.Config{
		SigningKey: []byte(consts.SecretKey),
	}

	r.Use(echojwt.WithConfig(config))
	r.GET("/profile", api.GetProfile)
	return &api
}

func (api *Server) Run() {
	api.server.Logger.Fatal(api.server.Start(api.address))
}
