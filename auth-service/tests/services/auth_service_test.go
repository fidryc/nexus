package servicestests

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/fidryc/nexus/auth-service/internal/config"
	"github.com/fidryc/nexus/auth-service/internal/domain"
	"github.com/fidryc/nexus/auth-service/internal/logger"
	"github.com/fidryc/nexus/auth-service/internal/services"
	jwtutils "github.com/fidryc/nexus/auth-service/internal/utils/jwt"
	"github.com/fidryc/nexus/auth-service/tests/mocks"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetAuthService() *services.AuthService {
	conf := config.NewTestConfig()

	logger := logger.MustLoad(conf.Env)

	logger.Debug(conf.Env)
	client := mocks.NewMockUserClient()
	jwtHelper, err := jwtutils.New(conf.KeysConfig.PublicKey, conf.KeysConfig.PrivateKey)
	if err != nil {
		panic(err)
	}

	cacheClient := mocks.NewMockCacheClient()
	authSrvc := services.NewAuthService(conf, logger, client, jwtHelper, cacheClient)
	return authSrvc
}

func TestRegister(t *testing.T) {
	auth := GetAuthService()

	tests := []struct {
		name string
		user domain.UserRegisterSchema
		err  error
	}{
		{
			name: "success",
			user: domain.UserRegisterSchema{
				Username: "test123",
				Email:    "test@gmail.com",
				Password: "Test123456",
			},
		},
		{
			name: "invalid email",
			user: domain.UserRegisterSchema{
				Username: "test123",
				Email:    "invalid",
				Password: "Test123456",
			},
			err: services.ErrInvalidEmail,
		},
		{
			name: "invalid password",
			user: domain.UserRegisterSchema{
				Username: "test123",
				Email:    "test@gmail.com",
				Password: "123",
			},
			err: services.ErrInvalidPassword,
		},
		{
			name: "invalid username",
			user: domain.UserRegisterSchema{
				Username: "12345678901234567",
				Email:    "test@gmail.com",
				Password: "Test123456",
			},
			err: services.ErrInvalidUsername,
		},
		{
			name: "email equals password",
			user: domain.UserRegisterSchema{
				Username: "test123",
				Email:    "abc123456",
				Password: "abc123456",
			},
			err: services.ErrEmailEqualPwd,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := auth.Register(context.Background(), tt.user)

			if !errors.Is(err, tt.err) {
				fmt.Printf("%s", tt.name)
				t.Fatalf("expected %v, got %v", tt.err, err)
			}
		})
	}
}

func TestRegisterAlreadyExists(t *testing.T) {
	auth := GetAuthService()

	user := domain.UserRegisterSchema{
		Username: "alex",
		Email:    "alex@gmail.com",
		Password: "Test123456",
	}

	_, err := auth.Register(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name string
		user domain.UserRegisterSchema
	}{
		{
			name: "duplicate email",
			user: domain.UserRegisterSchema{
				Username: "another",
				Email:    "alex@gmail.com",
				Password: "Test123456",
			},
		},
		{
			name: "duplicate username",
			user: domain.UserRegisterSchema{
				Username: "alex",
				Email:    "another@gmail.com",
				Password: "Test123456",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := auth.Register(context.Background(), tt.user)

			if err == nil {
				t.Fatal("expected error")
			}

			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("expected grpc status error, got %v", err)
			}

			if st.Code() != codes.AlreadyExists {
				t.Fatalf("expected AlreadyExists, got %v", st.Code())
			}
		})
	}
}

func TestLogin(t *testing.T) {
	auth := GetAuthService()

	user := domain.UserRegisterSchema{
		Username: "alex",
		Email:    "alex@gmail.com",
		Password: "Test123456",
	}

	_, err := auth.Register(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		login     domain.UserLoginSchema
		wantErr   error
		wantToken bool
	}{
		{
			name: "success",
			login: domain.UserLoginSchema{
				Email:    user.Email,
				Password: user.Password,
			},
			wantToken: true,
		},
		{
			name: "user not found",
			login: domain.UserLoginSchema{
				Email:    "none@gmail.com",
				Password: "Test123456",
			},
			wantErr: services.ErrNotFound,
		},
		{
			name: "invalid password",
			login: domain.UserLoginSchema{
				Email:    user.Email,
				Password: "WrongPassword123",
			},
			wantErr: services.ErrInvalidLoginPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := auth.Login(context.Background(), tt.login)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v got %v", tt.wantErr, err)
			}

			if tt.wantToken {
				if tokens == nil {
					t.Fatal("tokens == nil")
				}
				if tokens.AccessToken == "" {
					t.Fatal("empty access token")
				}
				if tokens.RefreshToken == "" {
					t.Fatal("empty refresh token")
				}
			}
		})
	}
}

func TestRefresh(t *testing.T) {
	auth := GetAuthService()

	user := domain.UserRegisterSchema{
		Username: "alex",
		Email:    "alex@gmail.com",
		Password: "Test123456",
	}

	_, err := auth.Register(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}

	tokens, err := auth.Login(context.Background(), domain.UserLoginSchema{
		Email:    user.Email,
		Password: user.Password,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("success", func(t *testing.T) {
		newTokens, err := auth.Refresh(tokens.RefreshToken)
		if err != nil {
			t.Fatal(err)
		}

		if newTokens.AccessToken == "" {
			t.Fatal("empty access token")
		}

		if newTokens.RefreshToken == "" {
			t.Fatal("empty refresh token")
		}

		if newTokens.RefreshToken == tokens.RefreshToken {
			t.Fatal("refresh token wasn't rotated")
		}
	})

	t.Run("reuse old refresh", func(t *testing.T) {
		_, err := auth.Refresh(tokens.RefreshToken)

		if !errors.Is(err, services.ErrInvalidTokens) {
			t.Fatalf("expected %v got %v", services.ErrInvalidTokens, err)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := auth.Refresh("invalid-token")

		if !errors.Is(err, services.ErrInvalidTokens) {
			t.Fatalf("expected %v got %v", services.ErrInvalidTokens, err)
		}
	})
}
