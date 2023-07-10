package entity

import (
	"absensi_api/modules/lib"
	"absensi_api/modules/lib/dto"
	"context"
)

// UserUseCase
type LibUseCase interface {
}

// UserRepository
type LibRepository interface {
	GetKPelayanan(ctx context.Context) (res []lib.KPelayanan, err error)
	GetVersion(ctx context.Context) (res lib.Version, err error)
	GetAllKVitalSign(ctx context.Context) (res []lib.KVitalSign, err error)
	GetAllKICD10(ctx context.Context) (res []lib.KICD10, err error)
	GetAllSoapPasien(ctx context.Context) (res []lib.DcpptSoapPasien, err error)
	GetJadwalDokter(ctx context.Context) (res []lib.KJadwalDokter, err error)
	GetDebitur(ctx context.Context) (res []lib.KDebitur, err error)
	GetDosis(ctx context.Context) (res []lib.KFARDosis, err error)
	GetGolongan(ctx context.Context) (res []lib.KFARGolongan, err error)
	GetKemasan(ctx context.Context) (res []lib.KFARKemasan, err error)
	GetKomposisi(ctx context.Context) (res []lib.KFARKomposisi, err error)
	GetPenggunaan(ctx context.Context) (res []lib.KFarPenggunaan, err error)
	GetSatuan(ctx context.Context) (res []lib.KFarSatuan, err error)
	GetSuku(ctx context.Context) (res []lib.KSuku, err error)
	GetProcedure(ctx context.Context) (res []lib.KProcedure, err error)
	GetRuangKasus(ctx context.Context) (res []lib.KRuangKasus, err error)
	GetKRuangPerawatan(ctx context.Context) (res []lib.KRuangPerawatan, err error)
	GetInventory(ctx context.Context) (res []lib.KInventory, err error)
	GetBankData(ctx context.Context, kategori string) (res []lib.KBankData, err error)
	GetDataICD10(ctx context.Context, kode string) (res []lib.KIcd10, err error)
	GetICD10(ctx context.Context, kode string, limit int, offset int) (res []lib.KIcd10, err error)
}

// Mapper“
type ILibMapper interface {
	ToJadwalDokterMapper(data []lib.KJadwalDokter) (value []dto.JadwalDokterResult)
	ToInventoryMapper(data []lib.KInventory) (value []dto.InventoryResult)
}
