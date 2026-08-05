package grpcapp

import (
	"fmt"
	"log/slog"
	"net"

	grpchandlers "github.com/fidryc/nexus/auth-service/internal/grpc/handlers"
	"github.com/fidryc/nexus/auth-service/internal/services"
	"google.golang.org/grpc"
)

type GrpcApp struct {
	logger     *slog.Logger
	grpcServer *grpc.Server
	port       int
}

func NewApp(logger *slog.Logger, authService services.AuthService, port int) *GrpcApp {
	grpcServer := grpc.NewServer()
	grpchandlers.Register(grpcServer, authService, logger)

	return &GrpcApp{logger, grpcServer, port}
}

func (app *GrpcApp) Run() error {
	const op = "grpcapp.GrpcApp.Run"

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", app.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	logger := app.logger.With("port", app.port)

	logger.Info("Listen tcp")

	app.logger.Info("Start grpc server")
	err = app.grpcServer.Serve(listener)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (app *GrpcApp) MustRun() {
	err := app.Run()
	if err != nil {
		panic(err)
	}
}

func (app *GrpcApp) Stop() {
	app.logger.Debug("Stop grpc server")
	app.grpcServer.GracefulStop()
}
