package repository

import (
	"absensi_api/modules/version/dto"
	"absensi_api/modules/version/entity"
	"context"
	"errors"
	"log"

	"gorm.io/gorm"
)

type versionRepository struct {
	DB *gorm.DB
}

func NewVersionRepository(db *gorm.DB) entity.VersionRepository {
	return &versionRepository{
		DB: db,
	}
}

func (vr *versionRepository) GetVersion(ctx context.Context) (res dto.Version, err error) {

	query := `SELECT * from vicore_api.app_version`
	result := vr.DB.WithContext(ctx).Raw(query).Scan(&res)

	if result.Error != nil {
		log.Println(ctx, "[Error Query]", err)
		return res, errors.New("Version tidak ditemukan")
	}

	return res, nil

}
