package logger

import (
    "go.uber.org/zap"
    "github.com/yourorg/qrworkflow/internal/config"
)

func New(cfg *config.Config) *zap.Logger {
    lvl := zap.InfoLevel
    if err := lvl.Set(cfg.Logger.Level); err != nil {
        lvl = zap.InfoLevel
    }
    cfgLogger := zap.Config{
        Level:       zap.NewAtomicLevelAt(lvl),
        Development: false,
        Encoding:    "json",
        OutputPaths: []string{"stdout"},
        EncoderConfig: zap.NewProductionEncoderConfig(),
    }
    log, err := cfgLogger.Build()
    if err != nil {
        panic(err)
    }
    return log
}
