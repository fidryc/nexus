package handlers

import (
	"context"
	"errors"
	"log/slog"

	"github.com/fidryc/nexus/auth-service/internal/domain"
	"github.com/fidryc/nexus/auth-service/internal/services"
	authpb "github.com/fidryc/nexus/proto/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ServerAPI struct {
	authpb.UnimplementedAuthServiceServer
	authService services.AuthService
	logger      *slog.Logger
}

func Register(grpcServer *grpc.Server, authServer services.AuthService, logger *slog.Logger) {
	authpb.RegisterAuthServiceServer(grpcServer, &ServerAPI{authService: authServer, logger: logger})
}

func (grpc *ServerAPI) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.TokensResponse, error) {
	tokens, err := grpc.authService.Login(ctx, domain.UserLoginSchema{Email: req.Email, Password: req.Password})
	if err != nil {
		grpc.logger.Error("Failed Login", "err", err.Error())
		return nil, grpc.errorConvert(err)
	}
	return &authpb.TokensResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken}, nil
}

func (grpc *ServerAPI) Refresh(ctx context.Context, req *authpb.RefreshRequest) (*authpb.TokensResponse, error) {
	tokens, err := grpc.authService.Refresh(req.RefreshToken)
	if err != nil {
		grpc.logger.Error("Failed Refresh", "err", err.Error())
		return nil, grpc.errorConvert(err)
	}
	return &authpb.TokensResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken}, nil
}

func (grpc *ServerAPI) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.RegisterResponse, error) {
	uuid, err := grpc.authService.Register(ctx, domain.UserRegisterSchema{Username: req.Username, Email: req.Email, Password: req.Password})
	if err != nil {
		grpc.logger.Error("Failed Register", "err", err.Error())
		return nil, grpc.errorConvert(err)
	}
	return &authpb.RegisterResponse{UserId: uuid}, nil
}

func (grpc *ServerAPI) errorConvert(err error) error {
	switch {
	case errors.Is(err, services.ErrNotFound):
		return status.Error(codes.NotFound, "User not found")

	case errors.Is(err, services.ErrInvalidLoginPassword):
		return status.Error(codes.InvalidArgument, "Invalid password")

	case errors.Is(err, services.ErrInvalidTokens):
		return status.Error(codes.InvalidArgument, "Invalid refresh token")

	case errors.Is(err, services.ErrEmailEqualPwd):
		return status.Error(codes.InvalidArgument, "Email must not be equal to password")

	case errors.Is(err, services.ErrInvalidUsername):
		return status.Error(codes.InvalidArgument, "Invalid username")

	case errors.Is(err, services.ErrInvalidEmail):
		return status.Error(codes.InvalidArgument, "Invalid email")

	case errors.Is(err, services.ErrInvalidPassword):
		return status.Error(codes.InvalidArgument, "Invalid password")

	case errors.Is(err, services.ErrFailedCreateToken):
		return status.Error(codes.Internal, "Failed to create token")

	case errors.Is(err, services.ErrFailedSaveToken):
		return status.Error(codes.Internal, "Failed to save token")

	default:
		return status.Error(codes.Internal, "Internal server error")
	}
}
