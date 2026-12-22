package config

import (
	"time"
)

type ServerConfig struct {
	Address         string `env:"ADDRESS"`
	StoreSeconds    int64  `env:"STORE_INTERVAL"`
	FileStoragePath string `env:"FILE_STORAGE_PATH"`
	Restore         bool   `env:"RESTORE"`
	Dsn             string `env:"DATABASE_DSN"`
}

type CollectorConfig struct {
	PollInterval time.Duration `env:"POLL_INTERVAL"`
}

type SenderConfig struct {
	Address        string        `env:"ADDRESS"`
	ReportInterval time.Duration `env:"REPORT_INTERVAL"`
}

type AgentConfig struct {
	Collector CollectorConfig
	Sender    SenderConfig
}
