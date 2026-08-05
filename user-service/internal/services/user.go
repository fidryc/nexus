package services

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/fidryc/nexus/user-service/internal/domain"
	"github.com/fidryc/nexus/user-service/internal/repository"
	"github.com/google/uuid"
)

type UserService struct {
	userRepo   repository.UserRepository
	emailRegex *regexp.Regexp
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo, emailRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)}
}

func (u *UserService) Create(user domain.UserSchema) (uuid.UUID, error) {
	const op = "services.UserService.Create"
	var id uuid.UUID
	if !u.IsValidEmail(user.Email) {
		return id, ErrInvalidEmail
	}
	if user.HashedPassword == "" {
		return id, ErrInvalidHashedPassword
	}
	id, err := u.userRepo.CreateUser(user)
	if err != nil {
		if errors.Is(err, repository.ErrEmailUniqueConstraint) {
			return id, ErrEmailExists
		} else if errors.Is(err, repository.ErrUsernameUniqueConstraint) {
			return id, ErrUsernameExists
		}
		return id, fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

func (u *UserService) GetUserByID(id uuid.UUID) (*domain.UserDataSchema, error) {
	const op = "services.UserService.GetUserByID"

	user, err := u.userRepo.GetUserByID(id.String())

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNoRows):
			return nil, fmt.Errorf("%w:%w", ErrNoRows, err)
		}
		return nil, fmt.Errorf("%s:%w", op, err)
	}
	return &domain.UserDataSchema{
		Id:         user.Id,
		Username:   user.Username,
		Email:      user.Email,
		AvatarKey:  user.AvatarKey,
		CreatedAt:  user.CreatedAt,
		LastSeenAt: user.LastSeenAt,
	}, nil
}

func (u *UserService) GetCredentialsByEmail(email string) (domain.CredentialsUser, error) {
	const op = "services.UserService.GetCredentialsByEmail"

	creds, err := u.userRepo.GetCredentialsByEmail(email)
	if err != nil {
		if errors.Is(err, repository.ErrNoRows) {
			return creds, fmt.Errorf("%w: %w", ErrNoRows, err)
		}
		return creds, fmt.Errorf("%s: %w", op, err)
	}
	return creds, nil
}

func (u *UserService) IsValidEmail(email string) bool {
	return u.emailRegex.MatchString(email)
}
