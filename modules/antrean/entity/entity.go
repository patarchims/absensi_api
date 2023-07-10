package entity

import (
	"absensi_api/modules/antrean"
	"context"
)

// UserUseCase
type AntreanUseCase interface {
}

// UserRepository
type AntreanRepository interface {
	GetAntreanPasien(ctx context.Context, kodeDokter string) (res []antrean.AntrianPasien, err error)
	GetDetailPasien(ctx context.Context, noRm string) (res antrean.DprofilePasien, err error)
	GetRiwayatPasien(ctx context.Context, noRM string) (res []antrean.RiwayatPasien, err error)
	GetAntreanResep(ctx context.Context) (res []antrean.AntreanResep, err error)
	GetBookKamar(ctx context.Context) (res []antrean.BookKamar, err error)
}

// Mapper
type AntreanMapper interface {
}
