package service

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/tahernurdin/wac-costing-api-go/internal/apperrors"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"github.com/tahernurdin/wac-costing-api-go/internal/repository"
	"gorm.io/gorm"
)

type TransactionService struct {
	db     *gorm.DB
	txRepo repository.TransactionRepository
	ledger *WACLedgerService
}

func NewTransactionService(db *gorm.DB, txRepo repository.TransactionRepository, ledger *WACLedgerService) *TransactionService {
	return &TransactionService{db: db, txRepo: txRepo, ledger: ledger}
}

func (s *TransactionService) ListByType(ctx context.Context, txType domain.TransactionType, f dto.TransactionFilter) ([]domain.Transaction, int64, error) {
	return s.txRepo.ListByType(ctx, txType, f)
}

func (s *TransactionService) Create(ctx context.Context, txType domain.TransactionType, req interface{}) (*domain.Transaction, error) {
	tx, err := s.buildNew(txType, req)
	if err != nil {
		return nil, err
	}

	var result *domain.Transaction
	dbErr := s.db.WithContext(ctx).Transaction(func(gdb *gorm.DB) error {
		created, err := s.txRepo.Create(ctx, tx)
		if err != nil {
			if isDuplicateEntry(err) {
				return apperrors.DuplicateTransactionDate(tx.ProductID, tx.Date.Format("2006-01-02"))
			}
			return err
		}
		if err := s.ledger.RecalculateFrom(ctx, gdb, tx.ProductID, tx.Date); err != nil {
			return err
		}
		// Reload to pick up snapshot values written by RecalculateFrom.
		refreshed, err := s.txRepo.Find(ctx, created.ID)
		if err != nil {
			return err
		}
		result = refreshed
		return nil
	})
	return result, dbErr
}

func (s *TransactionService) Update(ctx context.Context, txType domain.TransactionType, id uint, req interface{}) (*domain.Transaction, error) {
	existing, err := s.txRepo.FindOfType(ctx, txType, id)
	if err != nil {
		return nil, apperrors.NotFound(string(txType))
	}

	newDate, newQty, newPrice, err := s.parseUpdateFields(txType, req)
	if err != nil {
		return nil, err
	}

	oldDate := existing.Date
	fromDate := oldDate
	if newDate.Before(oldDate) {
		fromDate = newDate
	}

	var result *domain.Transaction
	dbErr := s.db.WithContext(ctx).Transaction(func(gdb *gorm.DB) error {
		updated, err := s.txRepo.Update(ctx, existing, newDate, newQty, newPrice)
		if err != nil {
			if isDuplicateEntry(err) {
				return apperrors.DuplicateTransactionDate(existing.ProductID, newDate.Format("2006-01-02"))
			}
			return err
		}
		if err := s.ledger.RecalculateFrom(ctx, gdb, existing.ProductID, fromDate); err != nil {
			return err
		}
		refreshed, err := s.txRepo.Find(ctx, updated.ID)
		if err != nil {
			return err
		}
		result = refreshed
		return nil
	})
	return result, dbErr
}

func (s *TransactionService) Delete(ctx context.Context, txType domain.TransactionType, id uint) error {
	existing, err := s.txRepo.FindOfType(ctx, txType, id)
	if err != nil {
		return apperrors.NotFound(string(txType))
	}

	fromDate := existing.Date
	productID := existing.ProductID

	return s.db.WithContext(ctx).Transaction(func(gdb *gorm.DB) error {
		if err := s.txRepo.Delete(ctx, existing); err != nil {
			return err
		}
		return s.ledger.RecalculateFrom(ctx, gdb, productID, fromDate)
	})
}

// buildNew constructs a Transaction domain object from a store request.
func (s *TransactionService) buildNew(txType domain.TransactionType, req interface{}) (*domain.Transaction, error) {
	switch txType {
	case domain.TransactionTypePurchase:
		r := req.(dto.StorePurchaseRequest)
		date, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			return nil, err
		}
		qty, err := decimal.NewFromString(r.Quantity)
		if err != nil {
			return nil, err
		}
		price, err := decimal.NewFromString(r.BuyingPrice)
		if err != nil {
			return nil, err
		}
		return &domain.Transaction{
			ProductID:   r.ProductID,
			Type:        domain.TransactionTypePurchase,
			Date:        date,
			Quantity:    qty,
			BuyingPrice: &price,
		}, nil

	case domain.TransactionTypeSale:
		r := req.(dto.StoreSaleRequest)
		date, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			return nil, err
		}
		qty, err := decimal.NewFromString(r.Quantity)
		if err != nil {
			return nil, err
		}
		return &domain.Transaction{
			ProductID: r.ProductID,
			Type:      domain.TransactionTypeSale,
			Date:      date,
			Quantity:  qty,
		}, nil
	}
	return nil, nil
}

// parseUpdateFields extracts the mutable fields from an update request.
func (s *TransactionService) parseUpdateFields(txType domain.TransactionType, req interface{}) (time.Time, decimal.Decimal, *decimal.Decimal, error) {
	switch txType {
	case domain.TransactionTypePurchase:
		r := req.(dto.UpdatePurchaseRequest)
		date, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			return time.Time{}, decimal.Zero, nil, err
		}
		qty, err := decimal.NewFromString(r.Quantity)
		if err != nil {
			return time.Time{}, decimal.Zero, nil, err
		}
		price, err := decimal.NewFromString(r.BuyingPrice)
		if err != nil {
			return time.Time{}, decimal.Zero, nil, err
		}
		return date, qty, &price, nil

	case domain.TransactionTypeSale:
		r := req.(dto.UpdateSaleRequest)
		date, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			return time.Time{}, decimal.Zero, nil, err
		}
		qty, err := decimal.NewFromString(r.Quantity)
		if err != nil {
			return time.Time{}, decimal.Zero, nil, err
		}
		return date, qty, nil, nil
	}
	return time.Time{}, decimal.Zero, nil, nil
}

func isDuplicateEntry(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "Duplicate entry") ||
		strings.Contains(err.Error(), "1062")
}
