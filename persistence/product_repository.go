package persistence

import (
	"context"
	"product-app/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/gommon/log"
)

type IProductRepository interface {
	GetAllProducts() []domain.Product
}

type ProductRepository struct {
	dbPool *pgxpool.Pool
}

func NewProductRepository(dbPool *pgxpool.Pool) IProductRepository {
	return &ProductRepository{
		dbPool: dbPool,
	}
}

func (productRepository *ProductRepository) GetAllProducts() []domain.Product {
	ctx := context.Background()
	productRows, err := productRepository.dbPool.Query(ctx, "SELECT * FROM products")

	if err != nil {
		log.Error("Error while getting all products %v", err)
		return []domain.Product{}
	}
	return mapRowsToProducts(productRows)
}

func mapRowsToProducts(productRows pgx.Rows) []domain.Product {
	products := make([]domain.Product, 0)

	for productRows.Next() {
		var product domain.Product
		err := productRows.Scan(
			&product.Id,
			&product.Name,
			&product.Price,
			&product.Discount,
			&product.Store,
			&product.CreatedAt,
		)

		if err != nil {
			log.Error("Error while scanning product row %v", err)
			continue
		}

		products = append(products, product)
	}

	return products
}
