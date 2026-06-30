package domain

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string         `gorm:"not null;index"`
	SKU       string         `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time

	// Populated by the repository; not persisted.
	LatestTx *Transaction `gorm:"-"`
}
