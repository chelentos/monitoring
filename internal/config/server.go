package config

import (
	"flag"
	"math"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/chelentos/monitoring/internal/validation"
)

type serverConfigValues struct {
	Address         string `env:"ADDRESS"`
	StoreSeconds    int64  `env:"STORE_INTERVAL"`
	FileStoragePath string `env:"FILE_STORAGE_PATH"`
	Restore         bool   `env:"RESTORE"`
	Dsn             string `env:"DATABASE_DSN"`
}

func validateServerConfig(cfg serverConfigValues) error {
	err := validation.CheckAddr(cfg.Address)
	if err != nil {
		return err
	}

	err = validation.CheckIntRange(int(cfg.StoreSeconds), 0, math.MaxInt, "STORE_INTERVAL")

	if err != nil {
		return err
	}

	return nil
}

func parseServerCli(args []string) (serverConfigValues, error) {
	var cfg serverConfigValues

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&cfg.Address, "a", "localhost:8080", "address and port to run server")
	fs.Int64Var(&cfg.StoreSeconds, "i", 300, "metrics store interval")
	fs.StringVar(&cfg.FileStoragePath, "f", "metrics.json", "path to the metrics storage file")
	fs.BoolVar(&cfg.Restore, "r", true, "restore metrics from the storage file at startup")
	fs.StringVar(&cfg.Dsn, "d", "", "database dsn")

	parseErr := fs.Parse(args)
	if parseErr != nil {
		return serverConfigValues{}, parseErr
	}

	return cfg, nil
}

func parseServerEnv(cfg serverConfigValues, environ map[string]string) (serverConfigValues, error) {
	if environ == nil {
		environ = map[string]string{}
	}

	err := env.ParseWithOptions(&cfg, env.Options{
		Environment: environ,
	})
	if err != nil {
		return serverConfigValues{}, err
	}

	return cfg, nil
}

func ParseServerConfig(args []string) (ServerConfig, error) {
	cliCfg, errCli := parseServerCli(args)
	if errCli != nil {
		return ServerConfig{}, errCli
	}

	envCfg, errEnv := parseServerEnv(cliCfg, env.ToMap(os.Environ()))
	if errEnv != nil {
		return ServerConfig{}, errEnv
	}

	err := validateServerConfig(envCfg)
	if err != nil {
		return ServerConfig{}, err
	}

	return ServerConfig(envCfg), nil
}
