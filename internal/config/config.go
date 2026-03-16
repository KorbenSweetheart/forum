package config

import (
	"time"
)

const (
	Env               = "local"
	HTTPServerAddress = "localhost:8080"
	StaticPath        = "static"
	TemplatesPath     = "static/templates"
	Timeout           = 4 * time.Second
	IdleTimeout       = 60 * time.Second
	ShutdownTimeout   = 5 * time.Second
	DbStoragePath     = "data/sqlite/storage.db"
)
