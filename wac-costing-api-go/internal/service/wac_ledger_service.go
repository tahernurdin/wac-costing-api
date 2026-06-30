package service

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"github.com/tahernurdin/wac-costing-api-go/internal/apperrors"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/repository"
	"gorm.io/gorm"
)

// WACLedgerService replays the transaction chain for a product and recomputes
// all snapshot fields (wac_at_time, quantity_on_hand, value_on_hand,
// calculated_cost) using the Weighted Average Cost method.
type WACLedgerService struct {
	txRepo repository.TransactionRepository
}

func NewWACLedgerService(txRepo repository.TransactionRepository) *WACLedgerService {
	return &WACLedgerService{txRepo: txRepo}
}

// RecalculateFrom replays every live transaction for productID that falls on
// or after fromDate, updating each row's snapshot in place. It must be called
// inside a database transaction so that the row locks held by SnapshotBefore
// and ChainFrom are released atomically with the saves.
func (s *WACLedgerService) RecalculateFrom(ctx context.Context, db *gorm.DB, productID uint, fromDate time.Time) error {
	// Seed state from the last transaction that precedes fromDate.
	var qtyOnHand, valueOnHand, wac decimal.Decimal
	prior, err := s.txRepo.SnapshotBefore(ctx, db, productID, fromDate)
	if err != nil {
		return err
	}
	if prior != nil && prior.QuantityOnHand != nil {
		qtyOnHand = *prior.QuantityOnHand
		valueOnHand = *prior.ValueOnHand
		wac = *prior.WACAtTime
	}

	chain, err := s.txRepo.ChainFrom(ctx, db, productID, fromDate)
	if err != nil {
		return err
	}

	for i := range chain {
		tx := &chain[i]
		if err := s.apply(tx, &qtyOnHand, &valueOnHand, &wac); err != nil {
			return err
		}
		if err := s.txRepo.Save(ctx, db, tx); err != nil {
			return err
		}
	}
	return nil
}

func (s *WACLedgerService) apply(tx *domain.Transaction, qty, value, wac *decimal.Decimal) error {
	switch tx.Type {
	case domain.TransactionTypePurchase:
		price := *tx.BuyingPrice
		purchaseCost := tx.Quantity.Mul(price)
		newQty := qty.Add(tx.Quantity)
		newValue := value.Add(purchaseCost)

		var newWAC decimal.Decimal
		if newQty.IsZero() {
			newWAC = decimal.Zero
		} else {
			newWAC = newValue.Div(newQty)
		}

		*qty = newQty
		*value = newValue
		*wac = newWAC

		tx.WACAtTime = decPtr(newWAC)
		tx.QuantityOnHand = decPtr(newQty)
		tx.ValueOnHand = decPtr(newValue)
		tx.CalculatedCost = nil

	case domain.TransactionTypeSale:
		if tx.Quantity.GreaterThan(*qty) {
			return apperrors.InsufficientStock()
		}
		cogs := tx.Quantity.Mul(*wac)
		newQty := qty.Sub(tx.Quantity)
		newValue := value.Sub(cogs)

		*qty = newQty
		*value = newValue
		// WAC does not change on a sale.

		tx.CalculatedCost = decPtr(cogs)
		tx.WACAtTime = decPtr(*wac)
		tx.QuantityOnHand = decPtr(newQty)
		tx.ValueOnHand = decPtr(newValue)
	}
	return nil
}

func decPtr(d decimal.Decimal) *decimal.Decimal {
	return &d
}
