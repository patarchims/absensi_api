package entity

import (
	"absensi_api/modules/dokter"
	"absensi_api/modules/dokter/dto"
)

type DokterRepository interface {
	GetAllDokterRepository() (data []dokter.DokterModel, err error)
	GetAllInformasiRepository() (data []dokter.InformasiModel, err error)
	GetAllKBangsalRepository() (data []dokter.BangsalModel, err error)
	DataDokterRepository() (data []dokter.KTaripDokterModel, err error)
	CariDokterByKdPoliRepository(req dto.RequestCariDokter) (data []dokter.Dokter, err error)
}
