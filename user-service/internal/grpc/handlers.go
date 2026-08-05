package grpchandlers

import (
	"context"
	"errors"
	"log/slog"

	userpb "github.com/fidryc/nexus/proto/user"
	"github.com/fidryc/nexus/user-service/internal/domain"
	"github.com/fidryc/nexus/user-service/internal/services"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ServerAPI struct {
	userpb.UnimplementedUserServiceServer
	userService services.UserService
	logger      *slog.Logger
}

func Register(gRPC *grpc.Server, userService services.UserService, logger *slog.Logger) {
	userpb.RegisterUserServiceServer(gRPC, &ServerAPI{userService: userService, logger: logger})
}

func (s *ServerAPI) CreateUser(
	ctx context.Context,
	req *userpb.CreateUserRequest,
) (*userpb.CreateUserResponse, error) {

	id, err := s.userService.Create(
		domain.UserSchema{
			Username:       req.Username,
			Email:          req.Email,
			HashedPassword: req.HashedPassword,
		},
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEmailExists):
			return nil, status.Error(
				codes.AlreadyExists,
				"email already exists",
			)

		case errors.Is(err, services.ErrUsernameExists):
			return nil, status.Error(
				codes.AlreadyExists,
				"username already exists",
			)

		case errors.Is(err, services.ErrInvalidEmail):
			return nil, status.Error(
				codes.InvalidArgument,
				"email invalid",
			)

		case errors.Is(err, services.ErrInvalidHashedPassword):
			return nil, status.Error(
				codes.InvalidArgument,
				"hashed password invalid",
			)

		default:
			s.logger.Error("failed to create user", "err", err)

			return nil, status.Error(
				codes.Internal,
				"internal server error",
			)
		}
	}

	return &userpb.CreateUserResponse{
		Id: id.String(),
	}, nil
}

func (s *ServerAPI) GetUserByID(ctx context.Context, user *userpb.GetUserByIDRequest) (*userpb.GetUserByIDResponse, error) {
	parseUUID, err := uuid.Parse(user.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid user id")
	}

	userData, err := s.userService.GetUserByID(parseUUID)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrNoRows):
			return nil, status.Error(
				codes.NotFound,
				"not found",
			)
		default:
			s.logger.Error("failed to get creds", "err", err)

			return nil, status.Error(
				codes.Internal,
				"internal server error",
			)
		}
	}
	avKey := ""
	if userData.AvatarKey != nil {
		avKey = *userData.AvatarKey
	}
	return &userpb.GetUserByIDResponse{
		User: &userpb.User{
			Id:         userData.Id.String(),
			Username:   userData.Username,
			Email:      userData.Email,
			AvatarUrl:  avKey,
			CreatedAt:  timestamppb.New(userData.CreatedAt),
			LastSeenAt: timestamppb.New(userData.LastSeenAt),
		},
	}, nil

}

func (s *ServerAPI) GetCredentialsByEmail(ctx context.Context, user *userpb.GetCredentialsByEmailRequest) (*userpb.GetCredentialsByEmailResponse, error) {
	creds, err := s.userService.GetCredentialsByEmail(user.Email)

	if err != nil {

		switch {
		case errors.Is(err, services.ErrNoRows):
			return nil, status.Error(
				codes.NotFound,
				"not found",
			)

		default:
			s.logger.Error("failed to get creds", "err", err)

			return nil, status.Error(
				codes.Internal,
				"internal server error",
			)
		}
	}

	return &userpb.GetCredentialsByEmailResponse{
		Id:           creds.Id.String(),
		PasswordHash: creds.HashedPassword,
	}, nil
}
