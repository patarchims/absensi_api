package entity

import (
	"absensi_api/modules/dokter"
	"absensi_api/modules/dokter/dto"
	"context"
)

type DokterRepository interface {
	GetAllDokter(ctx context.Context) (data []dokter.DokterModel, err error)
	GetAllInformasi(ctx context.Context) (data []dokter.InformasiModel, err error)
	GetAllKBangsal(ctx context.Context) (data []dokter.BangsalModel, err error)
	DataDokter(ctx context.Context) (data []dokter.KTaripDokterModel, err error)
	CariDokterByKdPoli(ctx context.Context, req dto.RequestCariDokter) (data []dokter.Dokter, err error)
}
