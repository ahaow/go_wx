package global

import (
	"go_wx/config"
	"go_wx/internal/logger"

	"github.com/jmoiron/sqlx"
)

var (
	Config *config.Config
	Log    *logger.Logger
	DB     *sqlx.DB
)
