package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/fidryc/nexus/auth-service/internal/cache"
	"github.com/fidryc/nexus/auth-service/internal/config"
	"github.com/fidryc/nexus/auth-service/internal/domain"
	userclient "github.com/fidryc/nexus/auth-service/internal/grpc/clients"
	"github.com/fidryc/nexus/auth-service/internal/utils"
	jwtutils "github.com/fidryc/nexus/auth-service/internal/utils/jwt"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthService struct {
	logger      *slog.Logger
	config      *config.Config
	userClient  userclient.IUserClient
	jwtHelper   *jwtutils.JwtHelper
	cacheClient cache.ICacheClient
}

func NewAuthService(
	config *config.Config,
	logger *slog.Logger,
	userClient userclient.IUserClient,
	jwtHelper *jwtutils.JwtHelper,
	cacheClient cache.ICacheClient,
) *AuthService {
	return &AuthService{
		config:      config,
		logger:      logger,
		userClient:  userClient,
		jwtHelper:   jwtHelper,
		cacheClient: cacheClient,
	}
}

func (s AuthService) Register(ctx context.Context, user domain.UserRegisterSchema) (string, error) {
	const op = "services.AuthService.Register"
	if err := ValidateData(user); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	// TODO: Отправка email

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return "", err
	}
	// Сохранение через клиент по grpc в user service
	userReqCtx, cancel := context.WithTimeout(ctx, time.Duration(s.config.UserServiceConfig.TimeoutSeconds)*time.Second)
	defer cancel()

	id, err := s.userClient.CreateUser(userReqCtx, user.Username, user.Email, hashedPassword)
	if err != nil {
		return id, err
	}
	return id, nil
}

func (s AuthService) Login(ctx context.Context, user domain.UserLoginSchema) (*domain.TokensSchema, error) {
	userReqCtx, cancel := context.WithTimeout(ctx, time.Duration(s.config.UserServiceConfig.TimeoutSeconds)*time.Second)
	defer cancel()
	userCreds, err := s.userClient.GetCredentialsByEmail(userReqCtx, user.Email)
	s.logger.Debug(user.Email)

	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			return nil, err
		}
		switch st.Code() {
		case codes.NotFound:
			return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
		case codes.Internal:
			return nil, err
		default:
			return nil, err
		}
	}

	if err := utils.ValidatePassword(user.Password, userCreds.PasswordHash); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidLoginPassword, err)
	}

	accessToken, err := s.jwtHelper.CreateToken(
		uuid.New().String(),
		domain.ACCESS_TOKEN_TYPE,
		userCreds.Id,
		user.Email,
		domain.ACCESS_SECONDS_EXP,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailedCreateToken, err)
	}

	jti := uuid.New().String()
	refreshToken, err := s.jwtHelper.CreateToken(
		jti,
		domain.REFRESH_TOKEN_TYPE,
		userCreds.Id,
		user.Email,
		domain.REFRESH_SECONDS_EXP,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailedCreateToken, err)
	}

	// Сохраняем активную сессию в кеше для возможности делать рефреш
	err = s.cacheClient.Set(s.GetKeyCacheToken(jti, domain.REFRESH_TOKEN_TYPE), refreshToken, domain.REFRESH_SECONDS_EXP)

	if err != nil {
		return nil, ErrFailedSaveToken
	}

	return &domain.TokensSchema{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

// Проверка jwt, отдача новых токенов, проверка рефреш токена
func (s AuthService) Refresh(refreshToken string) (*domain.TokensSchema, error) {
	const op = "AuthService.Refresh"

	tokenData, err := s.jwtHelper.ParseToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, ErrInvalidTokens)
	}

	cacheOldKeyRefresh := s.GetKeyCacheToken(tokenData.Jti, tokenData.Type)
	_, err = s.cacheClient.Get(cacheOldKeyRefresh)
	if err != nil {
		if errors.Is(err, cache.ErrKeyNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrInvalidTokens)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	newAccessToken, err := s.jwtHelper.CreateToken(
		uuid.New().String(),
		domain.ACCESS_TOKEN_TYPE,
		tokenData.UserId,
		tokenData.Email,
		domain.ACCESS_SECONDS_EXP,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, ErrFailedCreateToken)
	}
	jtiRerfesh := uuid.New().String()
	newRefreshToken, err := s.jwtHelper.CreateToken(
		jtiRerfesh,
		domain.REFRESH_TOKEN_TYPE,
		tokenData.UserId,
		tokenData.Email,
		domain.REFRESH_SECONDS_EXP,
	)

	err = s.cacheClient.Set(s.GetKeyCacheToken(jtiRerfesh, domain.REFRESH_TOKEN_TYPE), newRefreshToken, domain.REFRESH_SECONDS_EXP)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Удаляем старую сессию
	err = s.cacheClient.Delete(cacheOldKeyRefresh)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &domain.TokensSchema{AccessToken: newAccessToken, RefreshToken: newRefreshToken}, nil
}

func (s AuthService) GetKeyCacheToken(jti string, typeToken string) string {
	return fmt.Sprintf("token:%s:%s", jti, typeToken)
}
