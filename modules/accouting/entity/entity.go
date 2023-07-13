package entity

import (
	"absensi_api/modules/accouting"
	"context"
)

// AntrianUseCase
type AcctUseCase interface {
}

// AntrianRepository
type AcctRepository interface {
	GetAllCabang(ctx context.Context) (res []accouting.KodeCabModel, err error)
}
