package repository

import (
    "gorm.io/gorm"
    "github.com/yourorg/qrworkflow/internal/model"
)

type WorkCenterRepo struct {
    db *gorm.DB
}

func NewWorkCenterRepo(db *gorm.DB) *WorkCenterRepo {
    return &WorkCenterRepo{db}
}
