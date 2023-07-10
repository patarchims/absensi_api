package repository

import (
	"absensi_api/modules/regional"
	"absensi_api/modules/regional/entity"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type regionalRepository struct {
	DB *gorm.DB
}

func NewRegionalRepository(db *gorm.DB) entity.RegionalRepository {
	return &regionalRepository{
		DB: db,
	}
}

func (rr *regionalRepository) GetAllProvinsi(ctx context.Context) (res []regional.Provinsi, err error) {
	query := "SELECT * FROM vicore_reg.provinsi"
	result := rr.DB.WithContext(ctx).Raw(query).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (rr *regionalRepository) GetAllKabupatenByProv(ctx context.Context, strProv string) (res []regional.Kabupaten, err error) {
	query := "SELECT * FROM vicore_reg.kabupaten WHERE id_prov=?"
	result := rr.DB.WithContext(ctx).Raw(query, strProv).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (rr *regionalRepository) GetAllKecamatanByKab(ctx context.Context, strKab string) (res []regional.Kecamatan, err error) {
	query := "SELECT * FROM vicore_reg.kecamatan WHERE id_kab=?"
	result := rr.DB.WithContext(ctx).Raw(query, strKab).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}
func (rr *regionalRepository) GetAllKelurahanByKec(ctx context.Context, strKel string) (res []regional.Kelurahan, err error) {
	query := "SELECT * FROM vicore_reg.kelurahan WHERE id_kec=?"
	result := rr.DB.WithContext(ctx).Raw(query, strKel).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (rr *regionalRepository) GetProvAndKab(ctx context.Context, strProv string) (res []regional.ProvAndKab, err error) {
	query := "SELECT a.nama AS provinsi, b.nama AS kabupaten FROM  vicore_reg.provinsi AS a LEFT JOIN vicore_reg.kabupaten  AS b ON  b.id_prov=a.id_prov WHERE a.nama=?"
	result := rr.DB.WithContext(ctx).Raw(query, strProv).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (rr *regionalRepository) GetKabAndKec(ctx context.Context, strKab string) (res []regional.KecAndKab, err error) {
	query := "SELECT a.nama AS kecamatan, b.nama AS kabupaten FROM  vicore_reg.kecamatan AS a LEFT JOIN vicore_reg.kabupaten AS b ON a.id_kab = b.id_kab WHERE b.nama=?"
	result := rr.DB.WithContext(ctx).Raw(query, strKab).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (rr *regionalRepository) GetKelurahanByKec(ctx context.Context, strKec string) (res []regional.KeluarahanModel, err error) {
	query := "SELECT a.nama AS kelurahan, b.nama AS kecamatan FROM  vicore_reg.kelurahan AS a INNER JOIN vicore_reg.kecamatan AS b ON b.id_kec = a.id_kec WHERE b.nama=?"
	result := rr.DB.WithContext(ctx).Raw(query, strKec).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}
