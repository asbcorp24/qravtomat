package service

import "github.com/yourorg/qrworkflow/internal/repository"

type DetailService struct {
    detailRepo *repository.DetailRepo
}

func NewDetailService(dr *repository.DetailRepo) *DetailService {
    return &DetailService{dr}
}
