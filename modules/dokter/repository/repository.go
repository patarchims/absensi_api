package repository

import (
	"absensi_api/modules/dokter"
	"absensi_api/modules/dokter/dto"
	"absensi_api/modules/dokter/entity"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type dokterRepository struct {
	DB *gorm.DB
}

func NewDokterRepository(db *gorm.DB) entity.DokterRepository {
	return &dokterRepository{
		DB: db,
	}
}

func (u *dokterRepository) GetAllDokter(ctx context.Context) (data []dokter.DokterModel, err error) {
	query := `SELECT * from vicore_api.ktaripdokter`
	result := u.DB.WithContext(ctx).Raw(query).Scan(&data)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return data, errors.New(message)
	}

	return data, nil
}

func (u *dokterRepository) GetAllInformasi(ctx context.Context) (data []dokter.InformasiModel, err error) {
	query := `SELECT * from vicore_api.informasi`
	result := u.DB.WithContext(ctx).Raw(query).Scan(&data)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return data, errors.New(message)
	}

	return data, nil

}

func (u *dokterRepository) GetAllKBangsal(ctx context.Context) (data []dokter.BangsalModel, err error) {
	query := `SELECT * from vicore_api.kbangsal`
	result := u.DB.WithContext(ctx).Raw(query).Scan(&data)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return data, errors.New(message)
	}

	return data, nil
}

func (u *dokterRepository) DataDokter(ctx context.Context) (data []dokter.KTaripDokterModel, err error) {
	query := "SELECT c.ktp, c.alamat_sekarang, c.filephoto, c.nama, c.jeniskelamin, c.usia, c.agama, c.pendidikan, c.status, a.iddokter, a.kode_spesialisasi, a.statusdokter,  a.taripdokter, b.nm, b.gelar FROM vicore_lib.ktaripdokter a INNER JOIN vicore_lib.kspesialisasi b ON a.kode_spesialisasi = b.kd  INNER JOIN vicore_hrd.kemployee c ON c.idk = a.iddokter"
	result := u.DB.WithContext(ctx).Raw(query).Scan(&data)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return data, errors.New(message)
	}

	return data, nil
}

func (u *dokterRepository) CariDokterByKdPoli(ctx context.Context, req dto.RequestCariDokter) (data []dokter.Dokter, err error) {
	query := "SELECT vicore_lib.ktaripdokter.iddokter, vicore_hrd.kemployee.nama FROM vicore_lib.ktaripdokter LEFT JOIN vicore_hrd.kemployee ON vicore_lib.ktaripdokter.iddokter=vicore_hrd.kemployee.idk  WHERE vicore_lib.ktaripdokter.maping_poli=?"
	result := u.DB.WithContext(ctx).Raw(query, req.KdPoli).Scan(&data)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return data, errors.New(message)
	}

	return data, err
}
