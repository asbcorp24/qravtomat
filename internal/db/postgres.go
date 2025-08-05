package db

import (
    "github.com/yourorg/qrworkflow/internal/config"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func Connect(cfg *config.Config) *gorm.DB {
    db, err := gorm.Open(postgres.Open(cfg.Database.URL), &gorm.Config{})
    if err != nil {
        panic(err)
    }
    return db
}
