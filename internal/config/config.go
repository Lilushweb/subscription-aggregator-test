package config

import (
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// DatabaseCfg — настройки подключения к PostgreSQL.
type DatabaseCfg struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	DB       string `yaml:"name"`
}

// ServerCfg — настройки HTTP-сервера.
type ServerCfg struct {
	Port string `yaml:"port"`
}

// YamlConfig — структура YAML-файла конфигурации.
type YamlConfig struct {
	Server   ServerCfg   `yaml:"server"`
	Database DatabaseCfg `yaml:"database"`
}

// Config — итоговая конфигурация приложения (.env с переопределением из YAML).
type Config struct {
	DatabaseCfg DatabaseCfg
	HTTPPort    string
}

// Load загружает конфигурацию: сначала .env, затем config.yaml (если есть).
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseCfg: DatabaseCfg{
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5433"),
			DB:       getEnv("DB_NAME", "subscriptions"),
		},
		HTTPPort: getEnv("APP_PORT", getEnv("HTTP_PORT", "8080")),
	}

	if path := getEnv("CONFIG_PATH", "config.yaml"); path != "" {
		data, err := os.ReadFile(path)
		if err == nil {
			var yamlCfg YamlConfig
			if err := yaml.Unmarshal(data, &yamlCfg); err == nil {
				if yamlCfg.Server.Port != "" {
					cfg.HTTPPort = yamlCfg.Server.Port
				}
				if yamlCfg.Database.Host != "" {
					cfg.DatabaseCfg.Host = yamlCfg.Database.Host
				}
				if yamlCfg.Database.Port != "" {
					cfg.DatabaseCfg.Port = yamlCfg.Database.Port
				}
				if yamlCfg.Database.User != "" {
					cfg.DatabaseCfg.User = yamlCfg.Database.User
				}
				if yamlCfg.Database.Password != "" {
					cfg.DatabaseCfg.Password = yamlCfg.Database.Password
				}
				if yamlCfg.Database.DB != "" {
					cfg.DatabaseCfg.DB = yamlCfg.Database.DB
				}
			}
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
