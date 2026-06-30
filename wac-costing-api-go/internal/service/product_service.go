package service

import (
	"context"

	"github.com/tahernurdin/wac-costing-api-go/internal/apperrors"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"github.com/tahernurdin/wac-costing-api-go/internal/repository"
	"gorm.io/gorm"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Paginate(ctx context.Context, f dto.ProductFilter) ([]domain.Product, int64, error) {
	return s.repo.Paginate(ctx, f)
}

func (s *ProductService) FindByID(ctx context.Context, id uint) (*domain.Product, error) {
	p, err := s.repo.Find(ctx, id)
	if err == gorm.ErrRecordNotFound {
		return nil, apperrors.NotFound("Product")
	}
	return p, err
}

func (s *ProductService) Create(ctx context.Context, req dto.StoreProductRequest) (*domain.Product, error) {
	if err := s.guardSKU(ctx, req.SKU, 0); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req.Name, req.SKU)
}

func (s *ProductService) Update(ctx context.Context, id uint, req dto.UpdateProductRequest) (*domain.Product, error) {
	p, err := s.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.guardSKU(ctx, req.SKU, p.ID); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, p, req.Name, req.SKU)
}

func (s *ProductService) Delete(ctx context.Context, id uint) error {
	p, err := s.FindByID(ctx, id)
	if err != nil {
		return err
	}
	hasTxns, err := s.repo.HasTransactions(ctx, p)
	if err != nil {
		return err
	}
	if hasTxns {
		return apperrors.ProductHasTransactions(id)
	}
	return s.repo.Delete(ctx, p)
}

func (s *ProductService) guardSKU(ctx context.Context, sku string, excludeID uint) error {
	exists, err := s.repo.ExistsLiveSKU(ctx, sku, excludeID)
	if err != nil {
		return err
	}
	if exists {
		return apperrors.DuplicateSKU(sku)
	}
	return nil
}
