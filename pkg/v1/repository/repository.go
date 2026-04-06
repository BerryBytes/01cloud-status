package repository

import (
	"github.com/berrybytes/01cloud-status/pkg/v1/models"

	"gorm.io/gorm"
)

type IRepository interface {
	IEvents
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) IRepository {
	return &Repository{
		db: db,
	}
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.EventLogs{},
	)
}
