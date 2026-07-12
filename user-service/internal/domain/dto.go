package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserDTO struct {
	id              uuid.UUID
	username        string
	email           string
	hashed_password string
	avatar_key      *string
	created_at      time.Time
	last_seen_at    time.Time
}
