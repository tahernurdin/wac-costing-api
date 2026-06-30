package mysql

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"gorm.io/gorm"
)

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *transactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Find(ctx context.Context, id uint) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.WithContext(ctx).Preload("Product").First(&tx, id).Error
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepository) FindOfType(ctx context.Context, txType domain.TransactionType, id uint) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.WithContext(ctx).
		Preload("Product").
		Where("id = ? AND type = ?", id, string(txType)).
		First(&tx).Error
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepository) Create(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error) {
	if err := r.db.WithContext(ctx).Create(tx).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Preload("Product").First(tx, tx.ID).Error; err != nil {
		return nil, err
	}
	return tx, nil
}

func (r *transactionRepository) Update(ctx context.Context, tx *domain.Transaction, date time.Time, qty decimal.Decimal, price *decimal.Decimal) (*domain.Transaction, error) {
	tx.Date = date
	tx.Quantity = qty
	tx.BuyingPrice = price
	if err := r.db.WithContext(ctx).Save(tx).Error; err != nil {
		return nil, err
	}
	return tx, nil
}

func (r *transactionRepository) Delete(ctx context.Context, tx *domain.Transaction) error {
	return r.db.WithContext(ctx).Delete(tx).Error
}

func (r *transactionRepository) ListByType(ctx context.Context, txType domain.TransactionType, f dto.TransactionFilter) ([]domain.Transaction, int64, error) {
	if f.PerPage <= 0 {
		f.PerPage = 15
	}
	if f.PerPage > 100 {
		f.PerPage = 100
	}
	if f.Page <= 0 {
		f.Page = 1
	}

	q := r.db.WithContext(ctx).Model(&domain.Transaction{}).
		Where("type = ?", string(txType))

	if f.ProductID != nil {
		q = q.Where("product_id = ?", *f.ProductID)
	}
	if f.DateFrom != "" {
		q = q.Where("date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		q = q.Where("date <= ?", f.DateTo)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var txns []domain.Transaction
	offset := (f.Page - 1) * f.PerPage
	err := q.Preload("Product").
		Order("date ASC, id ASC").
		Offset(offset).Limit(f.PerPage).
		Find(&txns).Error
	if err != nil {
		return nil, 0, err
	}

	return txns, total, nil
}

func (r *transactionRepository) SnapshotBefore(ctx context.Context, db *gorm.DB, productID uint, date time.Time) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := db.WithContext(ctx).
		Set("gorm:query_option", "FOR UPDATE").
		Where("product_id = ? AND date < ? AND deleted_at IS NULL", productID, date.Format("2006-01-02")).
		Order("date DESC, id DESC").
		First(&tx).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &tx, err
}

func (r *transactionRepository) ChainFrom(ctx context.Context, db *gorm.DB, productID uint, date time.Time) ([]domain.Transaction, error) {
	var txns []domain.Transaction
	err := db.WithContext(ctx).
		Set("gorm:query_option", "FOR UPDATE").
		Where("product_id = ? AND date >= ? AND deleted_at IS NULL", productID, date.Format("2006-01-02")).
		Order("date ASC, id ASC").
		Find(&txns).Error
	return txns, err
}

func (r *transactionRepository) Save(ctx context.Context, db *gorm.DB, tx *domain.Transaction) error {
	return db.WithContext(ctx).Save(tx).Error
}
