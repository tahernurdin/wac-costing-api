package repository

import (
	"context"

	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
)

type ProductRepository interface {
	Paginate(ctx context.Context, f dto.ProductFilter) ([]domain.Product, int64, error)
	Find(ctx context.Context, id uint) (*domain.Product, error)
	Create(ctx context.Context, name, sku string) (*domain.Product, error)
	Update(ctx context.Context, p *domain.Product, name, sku string) (*domain.Product, error)
	Delete(ctx context.Context, p *domain.Product) error
	HasTransactions(ctx context.Context, p *domain.Product) (bool, error)
	ExistsLiveSKU(ctx context.Context, sku string, excludeID uint) (bool, error)
}
