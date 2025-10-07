package repository

import (
	"errors"
	"fmt"
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


type TransactionRepo interface {
	Create(*model.Transaction) error
	Update(*model.Transaction) error
	FindByID(id string) (*model.Transaction, error)
	FindByExternalID(ext string) (*model.Transaction, error)
}


type transactionRepo struct { db *gorm.DB }


func NewDB(cfg config.Config) (*gorm.DB, error) {
	var (
	db *gorm.DB
	err error
	)
	switch cfg.DBDriver {
	case "postgres":
	    db, err = gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	case "sqlite":
		db, err = gorm.Open(sqlite.Dialector{
			DriverName: "sqlite", // ✅ pakai modernc driver
			DSN:        cfg.DBSource,
		}, &gorm.Config{})

	default:
		return nil, fmt.Errorf("unsupported DB driver: %s", cfg.DBDriver)
	}

	if err != nil { return nil, err }
	if err := db.AutoMigrate(&model.Transaction{}); err != nil { return nil, err }
	return db, nil
}


func NewTransactionRepo(db *gorm.DB) TransactionRepo { return &transactionRepo{db: db} }


func (r *transactionRepo) Create(t *model.Transaction) error { return r.db.Create(t).Error }
func (r *transactionRepo) Update(t *model.Transaction) error { return r.db.Save(t).Error }


func (r *transactionRepo) FindByID(id string) (*model.Transaction, error) {
	var t model.Transaction
	if err := r.db.First(&t, "id = ?", id).Error; err != nil { return nil, err }
	return &t, nil
}


func (r *transactionRepo) FindByExternalID(ext string) (*model.Transaction, error) {
	var t model.Transaction
	if err := r.db.Where("external_id = ?", ext).First(&t).Error; err != nil { return nil, err }
	return &t, nil
}


var ErrNotFound = errors.New("not found")