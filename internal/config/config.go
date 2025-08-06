// internal/config/config.go
package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Address string `mapstructure:"address"`
	} `mapstructure:"server"`

	Database struct {
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		Name     string `mapstructure:"name"`
		SSLMode  string `mapstructure:"sslmode"`
	} `mapstructure:"database"`

	JWT struct {
		Secret  string        `mapstructure:"secret"`
		Expires time.Duration `mapstructure:"expires"`
	} `mapstructure:"jwt"`

	Logger struct {
		Level string `mapstructure:"level"`
	} `mapstructure:"logger"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	// Дефолты
	viper.SetDefault("server.address", ":8080")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "")
	viper.SetDefault("database.name", "postgres")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("jwt.secret", "change_me_secret")
	viper.SetDefault("jwt.expires", "1h")
	viper.SetDefault("logger.level", "info")

	// ENV-переменные вида QRWORKFLOW_SERVICE_ADDRESS, QRWORKFLOW_LOGGER_LEVEL и т.д.
	viper.SetEnvPrefix("QRWORKFLOW")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}

	// Если в yaml остались плейсхолдеры вида "${VAR}", подставим из os.Getenv
	expand := func(s string) string {
		if strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}") {
			return os.Getenv(s[2 : len(s)-1])
		}
		return s
	}
	cfg.Server.Address = expand(cfg.Server.Address)
	cfg.Logger.Level = expand(cfg.Logger.Level)

	// Парсим длительность JWT
	durStr := viper.GetString("jwt.expires")
	dur, err := time.ParseDuration(durStr)
	if err != nil {
		return nil, fmt.Errorf("invalid duration %q: %w", durStr, err)
	}
	cfg.JWT.Expires = dur

	return &cfg, nil
}
