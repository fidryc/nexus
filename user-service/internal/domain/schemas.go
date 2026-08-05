package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserSchema struct {
	Username       string
	Email          string
	HashedPassword string
}

type UserCreateSchema struct {
	Username string
	Email    string
	Password string
}

type CredentialsUser struct {
	Id             uuid.UUID
	HashedPassword string
}

type UserDataSchema struct {
	Id         uuid.UUID
	Username   string
	Email      string
	AvatarKey  *string
	CreatedAt  time.Time
	LastSeenAt time.Time
}
