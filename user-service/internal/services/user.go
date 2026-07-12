package services

import (
	"github.com/fidryc/nexus/user-service/internal/domain"
	// "golang.org/x/crypto/bcrypt"
)

type UserService struct {
}

func (u *UserService) RegisterUser(user domain.UserCreateSchema) {
	// TODO: сделать отправку кода подверждения на email

	// hashed_password = utils.HashPassword()
}
