package main

import (
	"database/sql"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/fidryc/nexus/user-service/internal/config"
	lgr "github.com/fidryc/nexus/user-service/internal/logger"
	"github.com/fidryc/nexus/user-service/internal/migrator"
	"github.com/fidryc/nexus/user-service/internal/repository"
	"github.com/fidryc/nexus/user-service/migrations"
)

func main() {
	migrator := migrator.MustGetNewMigrator(migrations.FS, ".")

	conf := config.MustLoad()
	var conn *sql.DB
	var err error
	for i := 0; i < 10; i++ {
		conn, err = sql.Open("postgres", conf.GetDataBaseUrl())
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		panic(err)
	}
	err = migrator.ApplyMigrations(conn)
	conn.Close()
	if err != nil {
		panic(err)
	}

	logger := lgr.MustLoad("local")
	logger.Info(conf.DataBase.Host)
	repo := repository.NewUserRepository(conf, logger)
	// uuid := repo.CreateUser(domain.UserSchema{"dds", "dsd", "sd"})
	// logger.Debug(uuid.String())
	defer repo.Close()
}
