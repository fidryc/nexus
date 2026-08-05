package main

import (
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/fidryc/nexus/auth-service/internal/app"
	"github.com/fidryc/nexus/auth-service/internal/config"
	lgr "github.com/fidryc/nexus/auth-service/internal/logger"
)

func main() {
	conf := config.MustLoad()

	logger := lgr.MustLoad(conf.Env)

	app := app.NewApp(logger, conf)

	go app.GrpcApp.MustRun()
	app.GracefulShutdown()
}
