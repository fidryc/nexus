package app

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	grpcapp "github.com/fidryc/nexus/user-service/internal/app/grpc"
	"github.com/fidryc/nexus/user-service/internal/config"
	"github.com/fidryc/nexus/user-service/internal/repository"
	"github.com/fidryc/nexus/user-service/internal/services"
)

type App struct {
	logger     *slog.Logger
	GrpcApp    *grpcapp.GrpcApp
	repository *repository.UserRepository
}

func NewApp(logger *slog.Logger, config *config.Config, port int) *App {
	repository := repository.NewUserRepository(config, logger)
	userService := services.NewUserService(*repository)

	grpcApp := grpcapp.NewApp(logger, *userService, port)
	return &App{logger, grpcApp, repository}
}

func (app *App) Stop() {
	app.GrpcApp.Stop()
	app.repository.Close()
}

func (app *App) GracefulShutdown() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	app.Stop()
}
