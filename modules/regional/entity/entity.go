package entity

import (
	"absensi_api/modules/regional"
	"context"
)

type RegionalRepository interface {
	GetAllProvinsi(ctx context.Context) (res []regional.Provinsi, err error)
	GetAllKabupatenByProv(ctx context.Context, strProv string) (res []regional.Kabupaten, err error)
	GetAllKecamatanByKab(ctx context.Context, strKab string) (res []regional.Kecamatan, err error)
	GetAllKelurahanByKec(ctx context.Context, strKel string) (res []regional.Kelurahan, err error)
	GetProvAndKab(ctx context.Context, strProv string) (res []regional.ProvAndKab, err error)
	GetKabAndKec(ctx context.Context, strKab string) (res []regional.KecAndKab, err error)
	GetKelurahanByKec(ctx context.Context, strKec string) (res []regional.KeluarahanModel, err error)
}
