package models

import (
	"github.com/google/uuid"
)

// Units
type Unit struct {
	UnitCode string `gorm:"column:unit_code;primaryKey"`
}

// Details
type Detail struct {
	DetailID   uuid.UUID `gorm:"column:detail_id;type:uuid;primaryKey"`
	DetailName string    `gorm:"column:detail_name"`
}

// OperationTypes
type OperationType struct {
	OperationTypeID uuid.UUID `gorm:"column:operation_type_id;type:uuid;primaryKey"`
	Name            string    `gorm:"column:name"`
	UnitCategory    string    `gorm:"column:unit_category"`
}

// Equipment
type Equipment struct {
	EquipmentID   uuid.UUID `gorm:"column:equipment_id;type:uuid;primaryKey"`
	EquipmentName string    `gorm:"column:equipment_name"`
	UnitCode      string    `gorm:"column:unit_code"`
}

// ETP
type ETP struct {
	ETPID      uuid.UUID      `gorm:"column:etp_id;type:uuid;primaryKey"`
	UnitCode   string         `gorm:"column:unit_code"`
	DetailID   uuid.UUID      `gorm:"column:detail_id"`
	Detail     Detail         `gorm:"foreignKey:DetailID"`
	Operations []ETPOperation `gorm:"foreignKey:ETPID"`
}

// ETPOperations
type ETPOperation struct {
	ETPOperationID  uint          `gorm:"column:etp_operation_id;primaryKey;autoIncrement"`
	ETPID           uuid.UUID     `gorm:"column:etp_id;type:uuid"`
	OperationTypeID uuid.UUID     `gorm:"column:operation_type_id;type:uuid"`
	Ordinal         int           `gorm:"column:ordinal"`
	OperationType   OperationType `gorm:"foreignKey:OperationTypeID"`
	Equipments      []Equipment   `gorm:"many2many:etp_op_equipment;joinForeignKey:ETPOperationID;joinReferences:EquipmentID"`
}

// TableName overrides
func (ETP) TableName() string          { return "etp" }
func (ETPOperation) TableName() string { return "etp_operations" }
