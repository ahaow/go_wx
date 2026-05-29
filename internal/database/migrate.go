package database

import (
	"embed"

	"github.com/jmoiron/sqlx"
)

//go:embed schema/*.sql
var schemaFS embed.FS

// AutoMigrate 执行项目内维护的建表 SQL。
func AutoMigrate(db *sqlx.DB) error {
	files, err := schemaFS.ReadDir("schema")
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		sqlBytes, err := schemaFS.ReadFile("schema/" + file.Name())
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(sqlBytes)); err != nil {
			return err
		}
	}
	return nil
}
