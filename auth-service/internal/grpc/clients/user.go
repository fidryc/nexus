package userclient

import (
	"context"
	"log/slog"
	"time"

	userpb "github.com/fidryc/nexus/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	client userpb.UserServiceClient
	conn   *grpc.ClientConn
	logger *slog.Logger
}

func New(addr string, logger *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &Client{
		client: userpb.NewUserServiceClient(conn),
		conn:   conn,
		logger: logger,
	}, nil
}

func (c *Client) Close() error {
	err := c.conn.Close()
	if err != nil {
		c.logger.Error("Failed close user client grpc")
		return err
	}
	c.logger.Debug("Close user client grpc")
	return nil
}

func (c *Client) CreateUser(
	ctx context.Context,
	username string,
	email string,
	passwordHash string,
) (string, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := c.client.CreateUser(ctx, &userpb.CreateUserRequest{
		Username:       username,
		Email:          email,
		HashedPassword: passwordHash,
	})
	if err != nil {
		return "", err
	}

	return resp.Id, nil
}

func (c *Client) GetCredentialsByEmail(
	ctx context.Context,
	email string,
) (*userpb.GetCredentialsByEmailResponse, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return c.client.GetCredentialsByEmail(
		ctx,
		&userpb.GetCredentialsByEmailRequest{
			Email: email,
		},
	)
}

func (c *Client) GetUserByID(
	ctx context.Context,
	id string,
) (*userpb.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := c.client.GetUserByID(
		ctx,
		&userpb.GetUserByIDRequest{
			Id: id,
		},
	)
	if err != nil {
		return nil, err
	}

	return resp.User, nil
}
