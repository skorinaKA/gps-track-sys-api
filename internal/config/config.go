package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string `yaml:"env" env-default:"local"`
	StoragePath string `yaml:"storage_path"`
	PgSqlParams `yaml:"pgsql_params"`
	HTTPServer  `yaml:"http_sever"`
}

type HTTPServer struct {
	Address     string        `yaml:"address" env-required:"true"`
	Timeout     time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
}

type PgSqlParams struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Database string `yaml:"database"`
}

func (p *PgSqlParams) FormatDSN() string {
	//connectionStr := "user=youruser password=yourpassword dbname=yourdb sslmode=disable"
	return fmt.Sprintf("user=%s password=%s dbname=%s sslmode=disable", p.User, p.Password, p.Database)
}

func MustLoad() *Config { // "Must-" means that this function will panic instead of returning error
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH is not set")
	}

	// Check file existence
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Config file %s does not exist", configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("Couldn't read config %s", err)
	}

	return &cfg
}
