package dto

import "time"

type StoreProductRequest struct {
	Name string `json:"name" binding:"required,max=255"`
	SKU  string `json:"sku" binding:"required,max=255"`
}

type UpdateProductRequest struct {
	Name string `json:"name" binding:"required,max=255"`
	SKU  string `json:"sku" binding:"required,max=255"`
}

type ProductFilter struct {
	Search      string
	CreatedFrom string
	CreatedTo   string
	PerPage     int
	Page        int
}

type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	LastPage    int   `json:"last_page"`
}

type ProductResponse struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name"`
	SKU            string  `json:"sku"`
	QuantityOnHand *string `json:"quantity_on_hand"`
	ValueOnHand    *string `json:"value_on_hand"`
	WAC            *string `json:"wac"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ProductEmbedded is used inside transaction responses (omits inventory fields).
type ProductEmbedded struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	SKU  string `json:"sku"`
}

type ProductListResponse struct {
	Data []ProductResponse `json:"data"`
	Meta PaginationMeta    `json:"meta"`
}
