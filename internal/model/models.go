package model

import (
    "github.com/google/uuid"
)

type Unit struct {
    UnitCode string `gorm:"primaryKey;size:10"`
}

type Detail struct {
    DetailID   uuid.UUID `gorm:"type:uuid;primaryKey"`
    DetailName string
}

type OperationType struct {
    OperationTypeID uuid.UUID `gorm:"type:uuid;primaryKey"`
    Name            string
    UnitCategory    string
}

type Equipment struct {
    EquipmentID   uuid.UUID `gorm:"type:uuid;primaryKey"`
    EquipmentName string
    UnitCode      string
}

type ETP struct {
    ETPID    uuid.UUID `gorm:"type:uuid;primaryKey"`
    UnitCode string
    DetailID uuid.UUID
}

type ETPOperation struct {
    ETPOperationID uint `gorm:"primaryKey;autoIncrement"`
    ETPID          uuid.UUID
    OperationTypeID uuid.UUID
    Ordinal        int
}

type ETPOpEquipment struct {
    ETPOpEquipID   uint `gorm:"primaryKey;autoIncrement"`
    ETPOperationID uint
    EquipmentID    uuid.UUID
}

type WorkCenter struct {
    WorkCenterID uuid.UUID `gorm:"type:uuid;primaryKey"`
    Name         string
    UnitCode     string
}

type WorkCenterInventory struct {
    WorkCenterID uuid.UUID `gorm:"type:uuid;primaryKey"`
    InventoryNum string    `gorm:"primaryKey"`
}
