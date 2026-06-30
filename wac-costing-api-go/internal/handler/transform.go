package handler

import (
	"math"

	"github.com/shopspring/decimal"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
)

// round2 formats a decimal to 2 decimal places as a string pointer.
// Returns nil when d is nil.
func round2(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.StringFixed(2)
	return &s
}

func toProductResponse(p *domain.Product) dto.ProductResponse {
	r := dto.ProductResponse{
		ID:        p.ID,
		Name:      p.Name,
		SKU:       p.SKU,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
	if p.LatestTx != nil {
		r.QuantityOnHand = round2(p.LatestTx.QuantityOnHand)
		r.ValueOnHand = round2(p.LatestTx.ValueOnHand)
		// WAC is null when stock is depleted (quantity_on_hand == 0).
		if p.LatestTx.WACAtTime != nil && !p.LatestTx.WACAtTime.IsZero() {
			r.WAC = round2(p.LatestTx.WACAtTime)
		}
	} else {
		zero := "0.00"
		r.QuantityOnHand = &zero
		r.ValueOnHand = &zero
	}
	return r
}

func toProductEmbedded(p *domain.Product) dto.ProductEmbedded {
	if p == nil {
		return dto.ProductEmbedded{}
	}
	return dto.ProductEmbedded{ID: p.ID, Name: p.Name, SKU: p.SKU}
}

func toPurchaseResponse(tx *domain.Transaction) dto.PurchaseResponse {
	bp := ""
	if tx.BuyingPrice != nil {
		bp = tx.BuyingPrice.StringFixed(2)
	}
	return dto.PurchaseResponse{
		ID:             tx.ID,
		Type:           string(tx.Type),
		Date:           tx.Date.Format("2006-01-02"),
		ProductID:      tx.ProductID,
		Product:        toProductEmbedded(tx.Product),
		Quantity:       tx.Quantity.StringFixed(2),
		BuyingPrice:    bp,
		WAC:            round2(tx.WACAtTime),
		QuantityOnHand: round2(tx.QuantityOnHand),
		ValueOnHand:    round2(tx.ValueOnHand),
		CreatedAt:      tx.CreatedAt,
	}
}

func toSaleResponse(tx *domain.Transaction) dto.SaleResponse {
	return dto.SaleResponse{
		ID:             tx.ID,
		Type:           string(tx.Type),
		Date:           tx.Date.Format("2006-01-02"),
		ProductID:      tx.ProductID,
		Product:        toProductEmbedded(tx.Product),
		Quantity:       tx.Quantity.StringFixed(2),
		CalculatedCost: round2(tx.CalculatedCost),
		WAC:            round2(tx.WACAtTime),
		QuantityOnHand: round2(tx.QuantityOnHand),
		ValueOnHand:    round2(tx.ValueOnHand),
		CreatedAt:      tx.CreatedAt,
	}
}

func paginationMeta(total int64, page, perPage int) dto.PaginationMeta {
	lp := int(math.Ceil(float64(total) / float64(perPage)))
	if lp < 1 {
		lp = 1
	}
	return dto.PaginationMeta{
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lp,
	}
}
