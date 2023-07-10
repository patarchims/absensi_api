package repository

import (
	"absensi_api/modules/rme/entity"

	"gorm.io/gorm"
)

type RMERepository struct {
	DB *gorm.DB
}

func NewRMERepository(db *gorm.DB) entity.RMERepository {
	return &RMERepository{
		DB: db,
	}
}
