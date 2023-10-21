package repository

import (
	"absensi_api/modules/version/dto"
	"absensi_api/modules/version/entity"
	"errors"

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

func (vr *versionRepository) GetVersionRepository() (res dto.Version, err error) {

	query := `SELECT * from vicore_api.app_version`
	result := vr.DB.Raw(query).Scan(&res)

	if result.Error != nil {
		return res, errors.New("Version tidak ditemukan")
	}

	return res, nil

}
