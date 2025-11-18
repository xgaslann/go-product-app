package persistence

import (
	"context"
	"fmt"
	"os"
	"product-app/common/postgresql"
	"product-app/persistence"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

var productRepository persistence.IProductRepository
var dbPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	dbPool = postgresql.GetConnectionPool(ctx, postgresql.Config{
		Host:                  "localhost",
		Port:                  "6432",
		DbName:                "product_app_db",
		UserName:              "postgres",
		Password:              "3akqrtww",
		MaxConnections:        "10",
		MaxConnectionIdleTime: "30s",
	})

	productRepository = persistence.NewProductRepository(dbPool)
	exitCode := m.Run()
	dbPool.Close()
	os.Exit(exitCode)
}

func TestGetAllProducts(t *testing.T) {
	fmt.Println("TestGetAllProducts")
	fmt.Println(productRepository.GetAllProducts())
	fmt.Println(dbPool)
}
