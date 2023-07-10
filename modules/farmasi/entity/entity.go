package entity

import (
	"absensi_api/modules/farmasi"
	"absensi_api/modules/farmasi/dto"
	"context"
)

type FarmasiRepository interface {
	CekKodeBooking(ctx context.Context, req dto.GetAntreanFarmasiRequest) (res farmasi.AntreanOL, err error)
	InsertAntreanFarmasi(ctx context.Context, cekKodeBooking farmasi.AntreanOL) (res farmasi.AntreanResep, err error)
	CekKodeBookingAntreanResep(ctx context.Context, req dto.GetAntreanFarmasiRequest) (res farmasi.AntreanResep, err error)
	StatusAntreanFarmasi(ctx context.Context) (res farmasi.StatusAntrean, err error)
}

type FarmasiUseCase interface {
	AmbilAntreanFarmasi(ctx context.Context, req dto.GetAntreanFarmasiRequest) (res dto.AmbilAntreanFarmasiResponse, err error)
	StatusAntreanFarmasi(ctx context.Context, req dto.GetAntreanFarmasiRequest) (res dto.StatusAntreanFarmasiResponse, err error)
}
