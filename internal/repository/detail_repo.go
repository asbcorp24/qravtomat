package repository

import (
    "gorm.io/gorm"
    "github.com/yourorg/qrworkflow/internal/model"
)

type DetailRepo struct {
    db *gorm.DB
}

func NewDetailRepo(db *gorm.DB) *DetailRepo {
    return &DetailRepo{db}
}

func (r *DetailRepo) Create(detail *model.Detail) error {
    return r.db.Create(detail).Error
}

func (r *DetailRepo) GetByID(id string) (*model.Detail, error) {
    var d model.Detail
    if err := r.db.First(&d, "detail_id = ?", id).Error; err != nil {
        return nil, err
    }
    return &d, nil
}
