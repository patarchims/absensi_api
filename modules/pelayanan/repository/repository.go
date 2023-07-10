package repository

import (
	"absensi_api/modules/pelayanan"
	"absensi_api/modules/pelayanan/entity"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type pelayananRepository struct {
	DB *gorm.DB
}

func NewPelayananRepository(db *gorm.DB) entity.PelayanaRepository {
	return &pelayananRepository{
		DB: db,
	}
}

func (pu *pelayananRepository) GetPelayananByAllow(ctx context.Context) (res []pelayanan.KPelayanan, err error) {

	query := "SELECT * FROM vicore_lib.kpelayanan WHERE allow_book=?"
	result := pu.DB.WithContext(ctx).Raw(query, 1).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}
func (pu *pelayananRepository) GetAllPoli(ctx context.Context) (res []pelayanan.KPelayanan, err error) {

	query := "SELECT * FROM vicore_lib.kpelayanan WHERE pelayanan=?"
	result := pu.DB.WithContext(ctx).Raw(query, "POLIKLINIK").Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (pu *pelayananRepository) GetHasilRadiologiByID(ID string, ctx context.Context) (res []pelayanan.DPenmlablain, err error) {

	query := "SELECT * FROM vicore_his.dpenmlablain WHERE id=?"
	result := pu.DB.WithContext(ctx).Raw(query, ID).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil

}

func (pu *pelayananRepository) GetHistory(ctx context.Context, norm string) (res pelayanan.DRekap, err error) {
	var rekap pelayanan.DRekap

	ersr := pu.DB.Where("id = ?", norm).Preload("Drekap1", "noreg=?", rekap.Noreg).Find(&rekap).Error
	if ersr != nil {
		return rekap, err
	}

	return rekap, nil
}
func (pu *pelayananRepository) GetHistoryBilling(ctx context.Context, norm string) (res []pelayanan.DRekap, err error) {
	var rekap []pelayanan.DRekap

	ersr := pu.DB.Where("id = ?", norm).Preload("Drekap1").Find(&rekap).Error
	// ersr := pu.DB.Where("id = ?", norm).Preload("Drekap1", "noreg=?", rekap.).Find(&rekap).Error
	// ersr := pu.DB.Preload("Drekap1").Where("id = ?", norm).Find(&rekap).Error

	if ersr != nil {
		return rekap, err
	}

	return rekap, nil
}

func (pu *pelayananRepository) GetRiwayatBilling(ID string, ctx context.Context) (res []pelayanan.DRekap, err error) {
	query := "SELECT * FROM vicore_api.drekap WHERE id=?"
	result := pu.DB.WithContext(ctx).Raw(query, ID).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil

}

func (pu *pelayananRepository) GetPenLabByID(ID string, ctx context.Context) (res []pelayanan.DPenmlab, err error) {
	query := "SELECT * FROM vicore_api.dpenmlab WHERE id=?"
	result := pu.DB.WithContext(ctx).Raw(query, ID).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}

func (pu *pelayananRepository) GetRiwayatPelayananDRegister(ID string, ctx context.Context) (res []pelayanan.DRegister, err error) {
	query := "SELECT e.nama , d.no_sep AS sep, a.noreg, a.reg_insert_dttm AS tgl_kunjungan, a.id, a.umur, a.tipe_kunjungan, a.status_pelayanan, b.kelas, b.nama AS nama_dokter,  c.bagian AS nama_poli, c.pelayanan , c.maping_bpjs AS kode_poli, a.kd_debitur FROM vicore_his.dregister AS a LEFT JOIN vicore_hrd.kemployee AS b ON b.idk=a.kd_dokter LEFT JOIN vicore_lib.kpelayanan AS c ON c.kd_bag=a.kd_tujuan LEFT JOIN vicore_jkn.dsep AS d ON d.noreg=a.noreg LEFT JOIN vicore_his.dprofilpasien AS e ON e.id = a.id WHERE a.id=?"
	result := pu.DB.WithContext(ctx).Raw(query, ID).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}
	return res, nil
}
