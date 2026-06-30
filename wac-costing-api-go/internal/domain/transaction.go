package domain

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TransactionType string

const (
	TransactionTypePurchase TransactionType = "purchase"
	TransactionTypeSale     TransactionType = "sale"
)

type Transaction struct {
	ID             uint            `gorm:"primaryKey"`
	ProductID      uint            `gorm:"not null;index"`
	Type           TransactionType `gorm:"not null"`
	Date           time.Time       `gorm:"type:date;not null"`
	Quantity       decimal.Decimal `gorm:"type:decimal(15,2);not null"`
	BuyingPrice    *decimal.Decimal `gorm:"type:decimal(15,2)"`
	CalculatedCost *decimal.Decimal `gorm:"type:decimal(20,6)"`
	WACAtTime      *decimal.Decimal `gorm:"type:decimal(20,6)"`
	QuantityOnHand *decimal.Decimal `gorm:"type:decimal(15,2)"`
	ValueOnHand    *decimal.Decimal `gorm:"type:decimal(20,6)"`
	DeletedAt      gorm.DeletedAt   `gorm:"index"`
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Product *Product `gorm:"foreignKey:ProductID"`
}
