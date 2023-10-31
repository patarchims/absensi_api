package entity

import (
	"absensi_api/modules/accouting"
)

// AntrianUseCase
type AcctUseCase interface {
}

// AntrianRepository
type AcctRepository interface {
	GetAllCabangRepository() (res []accouting.KodeCabModel, err error)
}
