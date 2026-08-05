package repository

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/fidryc/nexus/user-service/internal/config"
	"github.com/fidryc/nexus/user-service/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DbPool *pgxpool.Pool
	logger *slog.Logger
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

	return &UserRepository{DbPool: dbPool, logger: logger}
}

func (repo *UserRepository) CreateUser(user domain.UserSchema) (uuid.UUID, error) {
	const op = "UserRepository.CreateUser"
	query := `
		INSERT INTO users (username, email, hashed_password)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var id uuid.UUID
	err := repo.DbPool.QueryRow(context.Background(), query, user.Username, user.Email, user.HashedPassword).Scan(&id)
	if err != nil {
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
	_, err := repo.DbPool.Exec(context.Background(), sql, avatar_key, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	repo.logger.Debug("method UpdateUserAvatarKey execute")
	return nil
}

func (repo *UserRepository) Close() {
	repo.DbPool.Close()
}
