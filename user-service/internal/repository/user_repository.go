package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/fidryc/nexus/user-service/internal/config"
	"github.com/fidryc/nexus/user-service/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DbPool         *pgxpool.Pool
	logger         *slog.Logger
	timeoutSeconds int
}

func NewUserRepository(conf *config.Config, logger *slog.Logger) *UserRepository {
	var dbPool *pgxpool.Pool
	for i := 0; i < 10; i++ {
		var err error
		dbPool, err = pgxpool.New(context.Background(), conf.GetDataBaseUrl())
		if err == nil {
			if err = dbPool.Ping(context.Background()); err == nil {
				break
			}
		}

		logger.Debug("Waiting for db")
		time.Sleep(2 * time.Second)
	}

	// Проверяем соединение с помощью Ping
	err := dbPool.Ping(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ping не удался: %v\n", err)
		panic(err)
	}
	logger.Debug("Db connect")

	return &UserRepository{DbPool: dbPool, logger: logger, timeoutSeconds: conf.DataBase.TimeoutSeconds}
}

func (repo *UserRepository) CreateUser(user domain.UserSchema) (uuid.UUID, error) {
	const op = "UserRepository.CreateUser"
	query := `
		INSERT INTO users (username, email, hashed_password)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var id uuid.UUID

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(repo.timeoutSeconds)*time.Second)
	defer cancel()
	err := repo.DbPool.QueryRow(ctx, query, user.Username, user.Email, user.HashedPassword).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				switch pgErr.ConstraintName {
				case "users_email_key":
					return id, fmt.Errorf("%w: %w", ErrEmailUniqueConstraint, err)
				case "users_username_key":
					return id, ErrUsernameUniqueConstraint
				default:
					return id, ErrUniqueConstraint
				}
			}
		}
		return id, fmt.Errorf("%s: %w", op, err)
	}
	repo.logger.Debug("method CreateUser execute")
	return id, nil
}

func (repo *UserRepository) UpdateUserAvatarKey(id uuid.UUID, avatar_key string) error {
	sql := `
		UPDATE users 
		SET avatar_key = $1
		WHERE id = $2
	`
	const op = "UserRepository.UpdateUserAvatarKey"

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(repo.timeoutSeconds)*time.Second)
	defer cancel()

	_, err := repo.DbPool.Exec(ctx, sql, avatar_key, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	repo.logger.Debug("method UpdateUserAvatarKey execute")
	return nil
}

func (repo *UserRepository) GetCredentialsByEmail(email string) (domain.CredentialsUser, error) {
	sql := `
		SELECT id, hashed_password
		FROM users
		WHERE email = $1;
	`
	const op = "UserRepository.GetCredentialsByEmail"
	credentials := domain.CredentialsUser{}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(repo.timeoutSeconds)*time.Second)
	defer cancel()

	err := repo.DbPool.QueryRow(ctx, sql, email).Scan(&credentials.Id, &credentials.HashedPassword)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return credentials, fmt.Errorf("%w: %w", ErrNoRows, err)
		}
		return credentials, fmt.Errorf("%s: %w", op, err)
	}
	return credentials, nil
}

func (repo *UserRepository) GetUserByID(id string) (domain.UserDTO, error) {
	sql := `
		SELECT id, username, email, hashed_password, avatar_key, created_at, last_seen_at
		FROM users
		WHERE id = $1;
	`
	const op = "UserRepository.GetCredentialsByEmail"
	user := domain.UserDTO{}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(repo.timeoutSeconds)*time.Second)
	defer cancel()

	err := repo.DbPool.QueryRow(ctx, sql, id).Scan(&user.Id, &user.Username, &user.Email, &user.HashedPassword, &user.AvatarKey, &user.CreatedAt, &user.LastSeenAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, fmt.Errorf("%w: %w", ErrNoRows, err)
		}
		return user, fmt.Errorf("%s: %w", op, err)
	}
	return user, nil
}

func (repo *UserRepository) Close() {
	repo.logger.Debug("repo stop")
	repo.DbPool.Close()
}
