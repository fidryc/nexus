package userclient

import (
	"context"

	userpb "github.com/fidryc/nexus/proto/user"
)

type IUserClient interface {
	Close() error
	GetCredentialsByEmail(ctx context.Context, email string) (*userpb.GetCredentialsByEmailResponse, error)
	GetUserByID(ctx context.Context, id string) (*userpb.User, error)
	CreateUser(
		ctx context.Context,
		username string,
		email string,
		passwordHash string,
	) (string, error)
}
