package config

import (
	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		App            App
		HTTP           HTTP
		DB             DB
		CSVProcessing  CSVProcessing
	}

	App struct {
		Environment string `env:"ENVIRONMENT,required"`
	}

	HTTP struct {
		Port string `env:"HTTP_PORT" envDefault:"1002"`
	}

	DB struct {
		URL string `env:"DATABASE_URL,required"`
	}

	CSVProcessing struct {
		MaxFileSizeMB int64 `env:"CSV_MAX_FILE_SIZE_MB" envDefault:"500"`

		BatchSize int `env:"CSV_BATCH_SIZE" envDefault:"1000"`

		WorkerCount int `env:"CSV_WORKER_COUNT" envDefault:"4"`

		TempDir string `env:"CSV_TEMP_DIR" envDefault:"/tmp/csv-imports"`

		MaxErrorsStored int `env:"CSV_MAX_ERRORS_STORED" envDefault:"100"`
	}
)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
