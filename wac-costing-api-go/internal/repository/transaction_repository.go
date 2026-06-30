package repository

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"gorm.io/gorm"
)

type TransactionRepository interface {
	Find(ctx context.Context, id uint) (*domain.Transaction, error)
	FindOfType(ctx context.Context, txType domain.TransactionType, id uint) (*domain.Transaction, error)
	Create(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error)
	Update(ctx context.Context, tx *domain.Transaction, date time.Time, qty decimal.Decimal, price *decimal.Decimal) (*domain.Transaction, error)
	Delete(ctx context.Context, tx *domain.Transaction) error
	ListByType(ctx context.Context, txType domain.TransactionType, f dto.TransactionFilter) ([]domain.Transaction, int64, error)

	// SnapshotBefore returns the last live transaction for productID strictly
	// before date, locked for update within the provided DB transaction.
	SnapshotBefore(ctx context.Context, db *gorm.DB, productID uint, date time.Time) (*domain.Transaction, error)

	// ChainFrom returns all live transactions for productID on or after date
	// in chronological order, locked for update within the provided DB txn.
	ChainFrom(ctx context.Context, db *gorm.DB, productID uint, date time.Time) ([]domain.Transaction, error)

	// Save persists the recomputed snapshot fields of an existing transaction
	// within the provided DB transaction.
	Save(ctx context.Context, db *gorm.DB, tx *domain.Transaction) error
}
