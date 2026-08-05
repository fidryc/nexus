package mocks

import (
	"context"
	"sync"
	"time"

	userclient "github.com/fidryc/nexus/auth-service/internal/grpc/clients"
	userpb "github.com/fidryc/nexus/proto/user"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ userclient.IUserClient = (*MockUserClient)(nil)

type MockUserClient struct {
	mu sync.RWMutex

	usersByID    map[string]User
	idByEmail    map[string]string
	idByUsername map[string]string
}

func NewMockUserClient() *MockUserClient {
	usersByID := make(map[string]User)
	idByEmail := make(map[string]string)
	idByUsername := make(map[string]string)
	return &MockUserClient{
		usersByID:    usersByID,
		idByEmail:    idByEmail,
		idByUsername: idByUsername,
	}
}

func (m *MockUserClient) Close() error {
	return nil
}

func (m *MockUserClient) GetCredentialsByEmail(ctx context.Context, email string) (*userpb.GetCredentialsByEmailResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	id, ok := m.idByEmail[email]
	if !ok {
		return nil, status.Error(codes.NotFound, "not found user")
	}
	user := m.usersByID[id]
	return &userpb.GetCredentialsByEmailResponse{Id: user.Id, PasswordHash: user.PasswordHash}, nil
}

func (m *MockUserClient) GetUserByID(ctx context.Context, id string) (*userpb.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	user, ok := m.usersByID[id]
	if !ok {
		return nil, status.Error(codes.NotFound, "not found user")
	}
	return &userpb.User{
		Id:         user.Id,
		Username:   user.Username,
		Email:      user.Email,
		AvatarUrl:  "",
		CreatedAt:  timestamppb.New(user.CreatedAt),
		LastSeenAt: timestamppb.New(user.LastSeenAt),
	}, nil
}

func (m *MockUserClient) CreateUser(
	ctx context.Context,
	username string,
	email string,
	passwordHash string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.idByEmail[email]
	if ok {
		return "", status.Error(codes.AlreadyExists, "user exits")
	}
	_, ok = m.idByUsername[username]
	if ok {
		return "", status.Error(codes.AlreadyExists, "user exits")
	}

	user := User{Id: uuid.NewString(), Email: email, PasswordHash: passwordHash, Username: username, CreatedAt: time.Now(), LastSeenAt: time.Now()}

	m.idByEmail[email] = user.Id
	m.idByUsername[username] = user.Id
	m.usersByID[user.Id] = user

	return user.Id, nil
}
