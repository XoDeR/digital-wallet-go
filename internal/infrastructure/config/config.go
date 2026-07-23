package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	App      AppSection      `yaml:"app"`
	Server   ServerSection   `yaml:"server"`
	Database DatabaseSection `yaml:"database"`
	JWT      JWTSection      `yaml:"jwt"`
	Logging  LoggingSection  `yaml:"logging"`
	Webhook  WebhookSection  `yaml:"webhook"`
	Worker   WorkerSection   `yaml:"worker"`
	Admin    AdminSection    `yaml:"admin"`
}

type AppSection struct {
	Name        string `yaml:"name"`
	Environment string `yaml:"environment"`
	Debug       bool   `yaml:"debug"`
	Version     string `yaml:"version"`
}

type ServerSection struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type DatabaseSection struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	User            string        `yaml:"user"`
	Password        string        `yaml:"password"`
	Database        string        `yaml:"database"`
	SSLMode         string        `yaml:"sslmode"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type JWTSection struct {
	Secret               string        `yaml:"secret"`
	AccessTokenDuration  time.Duration `yaml:"access_token_duration"`
	RefreshTokenDuration time.Duration `yaml:"refresh_token_duration"`
	Issuer               string        `yaml:"issuer"`
}

type LoggingSection struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type WebhookSection struct {
	HMACSecret string `yaml:"hmac_secret"`
}

type WorkerSection struct {
	ReconciliationCron string `yaml:"reconciliation_cron"`
}

type AdminSection struct {
	Email    string `yaml:"email"`
	Password string `yaml:"password"`
}

func Load() (*AppConfig, error) {
	return LoadAppConfig("")
}

func LoadAppConfig(configPath string) (*AppConfig, error) {
	if configPath == "" {
		env := os.Getenv("ENVIRONMENT")
		if env == "" {
			env = "development"
		}
		envConfigPath := fmt.Sprintf("config/app.%s.yaml", envSuffix(env))
		if _, err := os.Stat(envConfigPath); err == nil {
			configPath = envConfigPath
		} else {
			configPath = "config/app.yaml"
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	applyEnvOverrides(&cfg)
	return &cfg, nil
}

func envSuffix(env string) string {
	switch env {
	case "test", "testing":
		return "test"
	case "production", "prod":
		return "prod"
	default:
		return "dev"
	}
}

func applyEnvOverrides(cfg *AppConfig) {
	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.Database.Port)
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.Database = v
	}
	if v := os.Getenv("SERVER_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.Server.Port)
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv("WEBHOOK_HMAC_SECRET"); v != "" {
		cfg.Webhook.HMACSecret = v
	}
	if v := os.Getenv("ENVIRONMENT"); v != "" {
		cfg.App.Environment = v
	}
	if v := os.Getenv("ADMIN_EMAIL"); v != "" {
		cfg.Admin.Email = v
	}
	if v := os.Getenv("ADMIN_PASSWORD"); v != "" {
		cfg.Admin.Password = v
	}
}
