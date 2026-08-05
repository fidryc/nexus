package app

import (
	"context"
	"fmt"
	"log/slog"
	"os/signal"
	"strconv"
	"syscall"

	grpcapp "github.com/fidryc/nexus/auth-service/internal/app/grpc"
	"github.com/fidryc/nexus/auth-service/internal/cache"
	"github.com/fidryc/nexus/auth-service/internal/config"
	userclient "github.com/fidryc/nexus/auth-service/internal/grpc/clients"
	"github.com/fidryc/nexus/auth-service/internal/services"
	jwtutils "github.com/fidryc/nexus/auth-service/internal/utils/jwt"
)

type App struct {
	logger      *slog.Logger
	GrpcApp     *grpcapp.GrpcApp
	cacheClient *cache.RedisClient
	userClient  *userclient.Client
}

func NewApp(logger *slog.Logger, conf *config.Config) *App {
	redisClient := cache.NewRedisClient(
		logger,
		conf.RedisConfig.Host,
		conf.RedisConfig.Port,
		conf.RedisConfig.Password,
		conf.RedisConfig.TimeoutSeconds,
	)
	// TODO: Вынести в конфиг - данные для подключения к сервисам
	userClient, err := userclient.New(fmt.Sprintf("%s:%s", conf.UserServiceConfig.Host, strconv.Itoa(conf.UserServiceConfig.Port)), logger)
	if err != nil {
		panic(err)
	}

	// TODO: Вынести в конфиг путь к ключам
	jwtHelper, err := jwtutils.New(conf.KeysConfig.PublicKey, conf.KeysConfig.PrivateKey)
	if err != nil {
		panic(err)
	}

	authService := services.NewAuthService(conf, logger, userClient, jwtHelper, redisClient)

	grpcApp := grpcapp.NewApp(logger, *authService, conf.GRPCServerConfig.Port)
	return &App{logger, grpcApp, redisClient, userClient}
}

func (app *App) Stop() {
	app.logger.Debug("Stop app")
	app.cacheClient.Close()
	app.GrpcApp.Stop()
	app.userClient.Close()
}

// Остановка с обработкой сигнала
func (app *App) GracefulShutdown() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	app.Stop()
}
