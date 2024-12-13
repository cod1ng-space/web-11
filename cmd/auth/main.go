package main

import (
	"github.com/cod1ng-space/web-11/internal/auth/api"
	"github.com/cod1ng-space/web-11/internal/auth/provider"
	"github.com/cod1ng-space/web-11/internal/auth/usecase"

	_ "github.com/lib/pq"
)

func main() {

	prv := provider.NewProvider("localhost", 5432, "postgres", "postgre", "sandbox")
	use := usecase.NewUsecase(prv)
	srv := api.NewServer("127.0.0.1", 8080, 32, use)

	srv.Run()
}
