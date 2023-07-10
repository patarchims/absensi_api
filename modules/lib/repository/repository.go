package repository

import (
	"absensi_api/modules/lib"
	"absensi_api/modules/lib/entity"
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type libRepository struct {
	DB *gorm.DB
}

func NewLibRepository(db *gorm.DB) entity.LibRepository {
	return &libRepository{
		DB: db,
	}
}

func (lu *libRepository) GetJadwalDokter(ctx context.Context) (res []lib.KJadwalDokter, err error) {
	query := `SELECT a.*, b.nama AS nama_dokter, c.nm AS spesialis, d.bagian AS nama_pelayanan FROM vicore_lib.ktaripdokter AS a LEFT JOIN vicore_hrd.kemployee AS b ON a.iddokter=b.idk LEFT JOIN vicore_lib.kspesialisasi AS c ON a.kode_spesialisasi=c.kd LEFT JOIN vicore_lib.kpelayanan AS d ON a.maping_poli=d.maping_bpjs`

	result := lu.DB.WithContext(ctx).Raw(query).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

// GET DEBITUR
func (lu *libRepository) GetDebitur(ctx context.Context) (res []lib.KDebitur, err error) {
	var results []lib.KDebitur

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

// GET DOSIS
func (lu *libRepository) GetDosis(ctx context.Context) (res []lib.KFARDosis, err error) {
	var results []lib.KFARDosis

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetGolongan(ctx context.Context) (res []lib.KFARGolongan, err error) {
	var results []lib.KFARGolongan

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetKPelayanan(ctx context.Context) (res []lib.KPelayanan, err error) {
	var results []lib.KPelayanan

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetVersion(ctx context.Context) (res lib.Version, err error) {

	query := `SELECT * from vicore_reg.app_version`
	result := lu.DB.WithContext(ctx).Raw(query).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil

}

func (lu *libRepository) GetAllKVitalSign(ctx context.Context) (res []lib.KVitalSign, err error) {
	var results []lib.KVitalSign

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetPenggunaan(ctx context.Context) (res []lib.KFarPenggunaan, err error) {
	var results []lib.KFarPenggunaan

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetSatuan(ctx context.Context) (res []lib.KFarSatuan, err error) {
	var results []lib.KFarSatuan

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetProcedure(ctx context.Context) (res []lib.KProcedure, err error) {
	var results []lib.KProcedure

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}
func (lu *libRepository) GetSuku(ctx context.Context) (res []lib.KSuku, err error) {
	var results []lib.KSuku

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetKRuangPerawatan(ctx context.Context) (res []lib.KRuangPerawatan, err error) {
	var results []lib.KRuangPerawatan

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetInventory(ctx context.Context) (res []lib.KInventory, err error) {
	var results []lib.KInventory

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetRuangKasus(ctx context.Context) (res []lib.KRuangKasus, err error) {
	var results []lib.KRuangKasus

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetKomposisi(ctx context.Context) (res []lib.KFARKomposisi, err error) {
	var results []lib.KFARKomposisi

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetAllKICD10(ctx context.Context) (res []lib.KICD10, err error) {
	var results []lib.KICD10

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetAllSoapPasien(ctx context.Context) (res []lib.DcpptSoapPasien, err error) {

	var results []lib.DcpptSoapPasien

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetICD10(ctx context.Context, kode string, limit int, offset int) (res []lib.KIcd10, err error) {
	var results []lib.KIcd10
	data := lu.DB.Where("code LIKE ?", "%"+kode+"%").Offset(offset).Limit(limit).Find(&results)

	if data.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		log.Logger.Info().Msg(message)
		return results, errors.New(message)
	}

	return results, nil

}
func (lu *libRepository) GetDataICD10(ctx context.Context, kode string) (res []lib.KIcd10, err error) {
	var results []lib.KIcd10

	data := lu.DB.Where("code=?", kode).Find(&results)

	if data.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		log.Logger.Info().Msg(message)
		return results, errors.New(message)
	}

	return results, nil

}
func (lu *libRepository) GetBankData(ctx context.Context, kategori string) (res []lib.KBankData, err error) {
	var results []lib.KBankData

	data := lu.DB.Where("kategori=?", kategori).Find(&results)

	if data.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		log.Logger.Info().Msg(message)
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *libRepository) GetKemasan(ctx context.Context) (res []lib.KFARKemasan, err error) {
	var kemasans []lib.KFARKemasan

	errs := lu.DB.Find(&kemasans).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return kemasans, errors.New(message)
	}

	return kemasans, nil

}
