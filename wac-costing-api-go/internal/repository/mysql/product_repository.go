package mysql

import (
	"context"
	"math"
	"time"

	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *productRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Paginate(ctx context.Context, f dto.ProductFilter) ([]domain.Product, int64, error) {
	if f.PerPage <= 0 {
		f.PerPage = 15
	}
	if f.PerPage > 100 {
		f.PerPage = 100
	}
	if f.Page <= 0 {
		f.Page = 1
	}

	q := r.db.WithContext(ctx).Model(&domain.Product{})

	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name LIKE ? OR sku LIKE ?", like, like)
	}
	if f.CreatedFrom != "" {
		t, err := time.Parse("2006-01-02", f.CreatedFrom)
		if err == nil {
			q = q.Where("created_at >= ?", t)
		}
	}
	if f.CreatedTo != "" {
		t, err := time.Parse("2006-01-02", f.CreatedTo)
		if err == nil {
			q = q.Where("created_at <= ?", t.Add(24*time.Hour-time.Nanosecond))
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []domain.Product
	offset := (f.Page - 1) * f.PerPage
	if err := q.Order("name ASC").Offset(offset).Limit(f.PerPage).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	// Populate LatestTx for each product.
	if len(products) > 0 {
		ids := make([]uint, len(products))
		for i, p := range products {
			ids[i] = p.ID
		}

		var txns []domain.Transaction
		// Subquery: for each product_id, pick the row with the latest date.
		err := r.db.WithContext(ctx).
			Where("product_id IN ? AND id IN (SELECT MAX(t2.id) FROM transactions t2 WHERE t2.deleted_at IS NULL AND t2.product_id IN ? GROUP BY t2.product_id, t2.date HAVING t2.date = (SELECT MAX(t3.date) FROM transactions t3 WHERE t3.deleted_at IS NULL AND t3.product_id = t2.product_id))", ids, ids).
			Find(&txns).Error
		if err != nil {
			return nil, 0, err
		}

		txMap := make(map[uint]*domain.Transaction, len(txns))
		for i := range txns {
			txMap[txns[i].ProductID] = &txns[i]
		}
		for i := range products {
			products[i].LatestTx = txMap[products[i].ID]
		}
	}

	return products, total, nil
}

func (r *productRepository) Find(ctx context.Context, id uint) (*domain.Product, error) {
	var p domain.Product
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}

	var latest domain.Transaction
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND deleted_at IS NULL", id).
		Order("date DESC, id DESC").
		First(&latest).Error
	if err == nil {
		p.LatestTx = &latest
	}

	return &p, nil
}

func (r *productRepository) Create(ctx context.Context, name, sku string) (*domain.Product, error) {
	p := &domain.Product{Name: name, SKU: sku}
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

func (r *productRepository) Update(ctx context.Context, p *domain.Product, name, sku string) (*domain.Product, error) {
	p.Name = name
	p.SKU = sku
	if err := r.db.WithContext(ctx).Save(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

func (r *productRepository) Delete(ctx context.Context, p *domain.Product) error {
	return r.db.WithContext(ctx).Delete(p).Error
}

func (r *productRepository) HasTransactions(ctx context.Context, p *domain.Product) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Transaction{}).
		Where("product_id = ?", p.ID).
		Count(&count).Error
	return count > 0, err
}

func (r *productRepository) ExistsLiveSKU(ctx context.Context, sku string, excludeID uint) (bool, error) {
	q := r.db.WithContext(ctx).
		Model(&domain.Product{}).
		Where("sku = ?", sku)
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	var count int64
	err := q.Count(&count).Error
	return count > 0, err
}

func lastPage(total int64, perPage int) int {
	if perPage <= 0 {
		return 1
	}
	return int(math.Ceil(float64(total) / float64(perPage)))
}
