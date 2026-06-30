package dto

import "time"

// --- Purchases ---

type StorePurchaseRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	Date        string `json:"date" binding:"required"`
	Quantity    string `json:"quantity" binding:"required"`
	BuyingPrice string `json:"buying_price" binding:"required"`
}

type UpdatePurchaseRequest struct {
	Date        string `json:"date" binding:"required"`
	Quantity    string `json:"quantity" binding:"required"`
	BuyingPrice string `json:"buying_price" binding:"required"`
}

// --- Sales ---

type StoreSaleRequest struct {
	ProductID uint   `json:"product_id" binding:"required"`
	Date      string `json:"date" binding:"required"`
	Quantity  string `json:"quantity" binding:"required"`
}

type UpdateSaleRequest struct {
	Date     string `json:"date" binding:"required"`
	Quantity string `json:"quantity" binding:"required"`
}

// --- Filters ---

type TransactionFilter struct {
	ProductID *uint
	DateFrom  string
	DateTo    string
	PerPage   int
	Page      int
}

// --- Responses ---

type PurchaseResponse struct {
	ID             uint            `json:"id"`
	Type           string          `json:"type"`
	Date           string          `json:"date"`
	ProductID      uint            `json:"product_id"`
	Product        ProductEmbedded `json:"product"`
	Quantity       string          `json:"quantity"`
	BuyingPrice    string          `json:"buying_price"`
	WAC            *string         `json:"wac"`
	QuantityOnHand *string         `json:"quantity_on_hand"`
	ValueOnHand    *string         `json:"value_on_hand"`
	CreatedAt      time.Time       `json:"created_at"`
}

type SaleResponse struct {
	ID             uint            `json:"id"`
	Type           string          `json:"type"`
	Date           string          `json:"date"`
	ProductID      uint            `json:"product_id"`
	Product        ProductEmbedded `json:"product"`
	Quantity       string          `json:"quantity"`
	CalculatedCost *string         `json:"calculated_cost"`
	WAC            *string         `json:"wac"`
	QuantityOnHand *string         `json:"quantity_on_hand"`
	ValueOnHand    *string         `json:"value_on_hand"`
	CreatedAt      time.Time       `json:"created_at"`
}

type TransactionListResponse struct {
	Data []interface{}  `json:"data"`
	Meta PaginationMeta `json:"meta"`
}
