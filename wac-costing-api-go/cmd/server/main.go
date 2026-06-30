package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	migrate "github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/go-sql-driver/mysql"
	"github.com/tahernurdin/wac-costing-api-go/internal/config"
	"github.com/tahernurdin/wac-costing-api-go/internal/handler"
	mysqlrepo "github.com/tahernurdin/wac-costing-api-go/internal/repository/mysql"
	"github.com/tahernurdin/wac-costing-api-go/internal/router"
	"github.com/tahernurdin/wac-costing-api-go/internal/service"
	"github.com/tahernurdin/wac-costing-api-go/migrations"
	gormMySQL "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, sqlDB, err := connectDB(cfg)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	if err := runMigrations(sqlDB, cfg.DBName); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// Repositories
	productRepo := mysqlrepo.NewProductRepository(db)
	transactionRepo := mysqlrepo.NewTransactionRepository(db)

	// Services
	authSvc := service.NewAuthService(db, cfg.JWTSecret, cfg.JWTTTLMinutes, cfg.BcryptCost)
	ledgerSvc := service.NewWACLedgerService(transactionRepo)
	productSvc := service.NewProductService(productRepo)
	transactionSvc := service.NewTransactionService(db, transactionRepo, ledgerSvc)

	// Handlers
	handlers := &router.Handlers{
		Auth:     handler.NewAuthHandler(authSvc),
		Product:  handler.NewProductHandler(productSvc),
		Purchase: handler.NewPurchaseHandler(transactionSvc),
		Sale:     handler.NewSaleHandler(transactionSvc),
	}

	r := gin.Default()
	router.Setup(r, handlers, authSvc)

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("starting server on %s", addr)
	srv := &http.Server{Addr: addr, Handler: r}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

func connectDB(cfg *config.Config) (*gorm.DB, *sql.DB, error) {
	db, err := gorm.Open(gormMySQL.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	return db, sqlDB, nil
}

func runMigrations(sqlDB *sql.DB, dbName string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}
	driver, err := migratemysql.WithInstance(sqlDB, &migratemysql.Config{DatabaseName: dbName})
	if err != nil {
		return fmt.Errorf("migration driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, dbName, driver)
	if err != nil {
		return fmt.Errorf("migrate init: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
