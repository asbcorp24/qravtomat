package service

import "github.com/yourorg/qrworkflow/internal/repository"

type ReportService struct {
    etpRepo *repository.ETPRepo
}

func NewReportService(er *repository.ETPRepo) *ReportService {
    return &ReportService{er}
}
