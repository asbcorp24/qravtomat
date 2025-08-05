package repository

import (
    "gorm.io/gorm"
    "github.com/yourorg/qrworkflow/internal/model"
)

type ETPRepo struct {
    db *gorm.DB
}

func NewETPRepo(db *gorm.DB) *ETPRepo {
    return &ETPRepo{db}
}

func (r *ETPRepo) Create(etp *model.ETP) error {
    return r.db.Create(etp).Error
}
