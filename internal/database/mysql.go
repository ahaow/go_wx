package database

import (
	"go_wx/config"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

func InitDB(cfg config.DatabaseConfig) *sqlx.DB {
	db, err := sqlx.Open(cfg.Mode, cfg.Dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetMaxOpenConns(cfg.MaxOpenCons)
	db.SetConnMaxLifetime(time.Hour)

	return db
}
