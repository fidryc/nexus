package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserDTO struct {
	Id             uuid.UUID
	Username       string
	Email          string
	HashedPassword string
	AvatarKey      *string
	CreatedAt      time.Time
	LastSeenAt     time.Time
}
