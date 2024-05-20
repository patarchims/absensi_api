package entity

import (
	"absensi_api/modules/accouting"
	"absensi_api/modules/accouting/dto"
)

// AntrianUseCase
type AcctUseCase interface {
}

// AntrianRepository
type AcctRepository interface {
	GetAllCabangRepository() (res []accouting.KodeCabModel, err error)
	GetAllKodeCabRepository() (res []accouting.KapalKodeCab, err error)
}

type AccountingMapper interface {
	ToMapperKodeCabb(data []accouting.KapalKodeCab) (res []dto.ResponseKodeCabb)
}
