package main

import (
	"database/sql"
	"time"

	"github.com/fidryc/nexus/chat-service/internal/config"
	"github.com/fidryc/nexus/chat-service/internal/migrator"
	"github.com/fidryc/nexus/chat-service/migrations"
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
}
