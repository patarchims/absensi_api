package entity

import (
	"absensi_api/modules/regional"
)

type RegionalRepository interface {
	GetAllProvinsiRepository() (res []regional.Provinsi, err error)
	GetAllKabupatenByProvRepository(strProv string) (res []regional.Kabupaten, err error)
	GetAllKecamatanByKabRepository(strKab string) (res []regional.Kecamatan, err error)
	GetAllKelurahanByKecRepository(strKel string) (res []regional.Kelurahan, err error)
	GetProvAndKabRepository(strProv string) (res []regional.ProvAndKab, err error)
	GetKabAndKecRepository(strKab string) (res []regional.KecAndKab, err error)
	GetKelurahanByKecRepository(strKec string) (res []regional.KeluarahanModel, err error)
}
