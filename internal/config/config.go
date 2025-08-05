package config

import (
    "github.com/spf13/viper"
    "time"
)

type Config struct {
    Server struct {
        Address string
    }
    Database struct {
        URL string
    }
    JWT struct {
        Secret  string
        Expires time.Duration
    }
    Logger struct {
        Level string
    }
}

func Load() *Config {
    v := viper.New()
    v.SetConfigName("config")
    v.AddConfigPath(".")
    v.SetEnvPrefix("QR")
    v.AutomaticEnv()
    if err := v.ReadInConfig(); err != nil {
        panic(err)
    }
    var cfg Config
    if err := v.Unmarshal(&cfg); err != nil {
        panic(err)
    }
    return &cfg
}
